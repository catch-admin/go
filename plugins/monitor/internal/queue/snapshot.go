package queue

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"slices"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/queue"
)

const (
	registryKey  = "monitor:queue:workers"
	idleKey      = "monitor:queue:idle"
	heartbeatTTL = time.Minute
)

// HTTP, scheduling and queue workers run in separate processes.
func HasSharedCache(ctx context.Context) bool {
	cfg := config.From(ctx).Cache
	store := cfg.Store
	if store == "failover" && len(cfg.FailoverStores) > 0 {
		store = cfg.FailoverStores[0]
	}
	return store != "memory" && store != "discard"
}

type Worker struct {
	ID         string    `json:"id"`
	Host       string    `json:"host"`
	PID        int       `json:"pid"`
	Connection string    `json:"connection"`
	Queues     []string  `json:"queues"`
	LastSeenAt time.Time `json:"last_seen_at"`
}

type Target struct {
	Connection string `json:"connection"`
	Queue      string `json:"queue"`
}

type Depth struct {
	Target
	Status          string     `json:"status"`
	Pending         *int64     `json:"pending"`
	Reserved        *int64     `json:"reserved"`
	Delayed         *int64     `json:"delayed"`
	OldestPendingAt *time.Time `json:"oldest_pending_at"`
}

type Snapshot struct {
	SampledAt      time.Time `json:"sampled_at"`
	CacheAvailable bool      `json:"cache_available"`
	Queues         []Depth   `json:"queues"`
	Workers        []Worker  `json:"workers"`
	History        []Point   `json:"history"`
}

// Retain queue names beyond the heartbeat so stalled queues remain visible.
type registry struct {
	Workers []Worker
	Targets []seenQueue
}

type seenQueue struct {
	Target
	LastSeen time.Time
}

func active(ctx context.Context) (registry, error) {
	r, _, err := cache.Get[registry](ctx, registryKey)
	r.prune(date.Now(ctx))
	return r, err
}

func (r *registry) prune(now time.Time) {
	r.Workers = slices.DeleteFunc(r.Workers, func(w Worker) bool {
		return now.Sub(w.LastSeenAt) >= heartbeatTTL
	})
	r.Targets = slices.DeleteFunc(r.Targets, func(q seenQueue) bool {
		return now.Sub(q.LastSeen) >= retention
	})
}

func heartbeat(ctx context.Context, host laravel.Host, id string) error {
	hostname, _ := os.Hostname()
	return merge(ctx, registryKey, func(r registry) registry {
		now := date.Now(ctx).UTC()
		r.prune(now)
		r.Workers = slices.DeleteFunc(r.Workers, func(w Worker) bool { return w.ID == id })
		r.Workers = append(r.Workers, Worker{
			ID: id, Host: hostname, PID: os.Getpid(), Connection: host.Connection, Queues: host.Queues, LastSeenAt: now,
		})
		for _, name := range host.Queues {
			t := Target{host.Connection, name}
			r.Targets = slices.DeleteFunc(r.Targets, func(q seenQueue) bool { return q.Target == t })
			r.Targets = append(r.Targets, seenQueue{t, now})
		}
		return r
	})
}

func depths(ctx context.Context, r registry) []Depth {
	q := queue.From(ctx)
	connection := q.DefaultConnection()
	name, _ := q.QueueOf(connection)
	defaultTarget := Target{connection, name}
	targets := []Target{defaultTarget}
	for _, seen := range r.Targets {
		if seen.Target != defaultTarget {
			targets = append(targets, seen.Target)
		}
	}
	slices.SortFunc(targets[1:], func(a, b Target) int {
		return cmp.Or(cmp.Compare(a.Connection, b.Connection), cmp.Compare(a.Queue, b.Queue))
	})

	probe, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	rows := make([]Depth, 0, len(targets))
	for _, t := range targets {
		d := Depth{Target: t, Status: "unsupported"}
		sizes, ok, err := q.Sizes(probe, t.Connection, t.Queue)
		if err != nil {
			d.Status = "unavailable"
		} else if ok {
			d.Status = "ok"
			d.Pending, d.Reserved, d.Delayed = &sizes.Pending, &sizes.Reserved, &sizes.Delayed
			if !sizes.OldestPending.IsZero() {
				d.OldestPendingAt = &sizes.OldestPending
			}
		}
		rows = append(rows, d)
	}
	return rows
}

func Read(ctx context.Context) Snapshot {
	now := date.Now(ctx).UTC()
	snapshot := Snapshot{
		SampledAt: now, Workers: []Worker{}, History: []Point{},
	}
	if !HasSharedCache(ctx) {
		snapshot.Queues = depths(ctx, registry{})
		return snapshot
	}
	// Leave time for live queue counts when the cache is unreachable.
	probe, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	r, err := active(probe)
	points, historyErr := history(probe, now)
	snapshot.Queues = depths(ctx, r)
	if err == nil && historyErr == nil {
		snapshot.CacheAvailable = true
		snapshot.History = points
		snapshot.Workers = append(snapshot.Workers, r.Workers...)
		slices.SortFunc(snapshot.Workers, func(a, b Worker) int { return cmp.Compare(a.ID, b.ID) })
	}
	return snapshot
}

func Sample(ctx context.Context) error {
	if !HasSharedCache(ctx) {
		return nil
	}
	r, err := active(ctx)
	if err != nil {
		return err
	}
	var pending int64
	idle := true
	for _, d := range depths(ctx, r) {
		switch d.Status {
		case "unavailable":
			return fmt.Errorf("monitor: cannot read queue %s/%s", d.Connection, d.Queue)
		case "unsupported":
			return nil
		}
		pending += *d.Pending
		idle = idle && *d.Pending == 0 && *d.Reserved == 0 && *d.Delayed == 0
	}
	at := date.Now(ctx).UTC().Truncate(time.Minute)
	// Only record the first zero after a queue drains.
	wasIdle, _, err := cache.Get[bool](ctx, idleKey)
	if err != nil || (idle && wasIdle) {
		return err
	}
	err = updateMinute(ctx, at, Point{Pending: &pending})
	if err != nil || idle == wasIdle {
		return err
	}
	if idle {
		return cache.Put(ctx, idleKey, true, retention)
	}
	return cache.Forget(ctx, idleKey)
}
