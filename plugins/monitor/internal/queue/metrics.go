package queue

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/queue"
)

const retention = 24 * time.Hour

type Point struct {
	SampledAt     time.Time `json:"sampled_at"`
	Pending       *int64    `json:"pending"`
	Succeeded     int64     `json:"succeeded"`
	Failed        int64     `json:"failed"`
	Retried       int64     `json:"retried"`
	Attempts      int64     `json:"attempts"`
	DurationMS    float64   `json:"duration_ms"`
	MaxDurationMS float64   `json:"max_duration_ms"`
}

func (p *Point) apply(delta Point) {
	if delta.Pending != nil {
		p.Pending = delta.Pending
	}
	p.Succeeded += delta.Succeeded
	p.Failed += delta.Failed
	p.Retried += delta.Retried
	p.Attempts += delta.Attempts
	p.DurationMS += delta.DurationMS
	p.MaxDurationMS = max(p.MaxDurationMS, delta.MaxDurationMS)
}

// Each worker drains its own buffer on a tick, including graceful shutdown.
type Collector struct {
	mu       sync.Mutex
	minutes  map[time.Time]Point
	workerID string
}

func (c *Collector) Record(ctx context.Context, e queue.JobProcessed) error {
	if !HasSharedCache(ctx) {
		return nil
	}
	ms := float64(e.Duration) / float64(time.Millisecond)
	p := Point{Attempts: 1, DurationMS: ms, MaxDurationMS: ms}
	switch e.Outcome {
	case queue.Succeeded:
		p.Succeeded++
	case queue.Failed:
		p.Failed++
	case queue.Retrying:
		p.Retried++
	}
	c.buffer(date.Now(ctx).UTC().Truncate(time.Minute), p)
	return nil
}

func (c *Collector) buffer(at time.Time, delta Point) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.minutes == nil {
		c.minutes = make(map[time.Time]Point)
	}
	p := c.minutes[at]
	p.apply(delta)
	c.minutes[at] = p
}

func (c *Collector) Tick(ctx context.Context) error {
	if !HasSharedCache(ctx) {
		return nil
	}
	host, _ := laravel.CurrentHost(ctx)
	c.mu.Lock()
	if c.workerID == "" {
		c.workerID = queue.NewID()
	}
	id := c.workerID
	minutes := c.minutes
	c.minutes = nil
	c.mu.Unlock()

	var heartbeatErr error
	if host.IsWorker() {
		heartbeatErr = heartbeat(ctx, host, id)
	}
	cutoff := date.Now(ctx).UTC().Truncate(time.Minute).Add(-retention)
	var flushErr error
	for at, delta := range minutes {
		if !at.After(cutoff) {
			continue
		}
		if err := updateMinute(ctx, at, delta); err != nil {
			flushErr = err
			c.buffer(at, delta)
		}
	}
	return errors.Join(heartbeatErr, flushErr)
}

// Group minutes by UTC hour so a 24-hour chart needs at most 25 cache keys.
type hour map[int]Point

func hourKey(at time.Time) string {
	return "monitor:queue:hour:" + at.UTC().Format("2006010215")
}

func merge[T any](ctx context.Context, key string, change func(T) T) error {
	const maxRetries = 3
	ctx = db.ReadFromWriter(db.TrackWrites(ctx))
	for range 1 + maxRetries {
		// Compare the original JSON. Re-encoding a map can reorder its keys.
		raw, found, err := cache.Get[jsontext.Value](ctx, key)
		if err != nil {
			return err
		}
		var old any
		var current T
		if found {
			if err := json.Unmarshal(raw, &current); err != nil {
				return err
			}
			old = raw
		}
		swapped, err := cache.CompareAndSwap(ctx, key, old, change(current), retention)
		if err != nil || swapped {
			return err
		}
	}
	return fmt.Errorf("monitor: concurrent updates to %s exceeded retry limit", key)
}

func updateMinute(ctx context.Context, at time.Time, delta Point) error {
	return merge(ctx, hourKey(at), func(points hour) hour {
		if points == nil {
			points = make(hour)
		}
		p := points[at.Minute()]
		p.SampledAt = at
		p.apply(delta)
		points[at.Minute()] = p
		return points
	})
}

func history(ctx context.Context, now time.Time) ([]Point, error) {
	end := now.UTC().Truncate(time.Minute)
	start := end.Add(-retention)
	keys := make([]string, 0, 25)
	for t := start.Truncate(time.Hour); !t.After(end); t = t.Add(time.Hour) {
		keys = append(keys, hourKey(t))
	}
	hours, err := cache.Many[hour](ctx, keys...)
	if err != nil {
		return nil, err
	}
	rows := []Point{}
	for _, points := range hours {
		for _, p := range points {
			if p.SampledAt.After(start) && !p.SampledAt.After(end) {
				rows = append(rows, p)
			}
		}
	}
	slices.SortFunc(rows, func(a, b Point) int { return a.SampledAt.Compare(b.SampledAt) })
	return rows, nil
}
