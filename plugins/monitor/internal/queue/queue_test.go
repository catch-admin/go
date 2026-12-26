package queue_test

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"go.catchadmin.com/catchadmin/exceltask"
	"go.catchadmin.com/catchadmin/tests/testapp"
	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queue"

	"plugins/admin/tests/admintest"
	"plugins/internal/plugintest"
	"plugins/monitor"
	metrics "plugins/monitor/internal/queue"
	"plugins/monitor/models"
)

const (
	queuesURL   = "/admin/monitor/queues"
	failuresURL = "/admin/monitor/failed-jobs"
)

type reportJob struct{ Token string }

type failurePage struct {
	Data []models.FailedJob `json:"data"`
}

func (reportJob) JobOptions() queue.Options { return queue.Options{Tries: 2} }

func (job reportJob) Handle(context.Context) error {
	if job.Token != "" {
		return errors.New("timeout private-error " + job.Token)
	}
	return nil
}

func queueClient(t *testing.T, env map[string]string) (*laraveltest.Client, *laraveltest.Client) {
	t.Helper()
	opts := plugintest.Options(monitor.Entry())
	opts.Jobs = []any{reportJob{}}
	opts.Migrations = append(opts.Migrations, db.Migration{Name: "create_cache", Run: cache.CreateTables})
	env["DB_QUEUE_FAILED_TABLE"] = "monitor_failures"
	c := testapp.New(t, opts, laraveltest.Env(env))
	plugintest.SetupManager(t, c)
	c.Command("catch:plugin:enable monitor").AssertSuccessful()
	c.FreezeSecond()
	return c, c.WithToken(admintest.Login(t, c, "manager", plugintest.Password))
}

func TestQueueMonitor(t *testing.T) {
	c, m := queueClient(t, map[string]string{"QUEUE_CONNECTION": "database", "DB_QUEUE": "reports", "CACHE_STORE": "database"})
	c.GetJSON(queuesURL).AssertUnauthorized()
	member := plugintest.Member(t, c)
	member.GetJSON(queuesURL).AssertForbidden()
	member.GetJSON(failuresURL).AssertForbidden()
	c.GetJSON(failuresURL).AssertUnauthorized()
	m.GetJSON(failuresURL + "?size=101").AssertUnprocessable()
	m.GetJSON(failuresURL + "?current=-1").AssertUnprocessable()
	ctx := c.Context()
	id, err := queue.Dispatch(ctx, reportJob{Token: "secret-value"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := queue.Delay(time.Hour).Dispatch(ctx, reportJob{}); err != nil {
		t.Fatal(err)
	}
	if err := metrics.Sample(ctx); err != nil {
		t.Fatal(err)
	}
	m.GetJSON(queuesURL).AssertOK().AssertHeader("Cache-Control", "no-store").
		AssertJSONPath("data.queues.0.queue", "reports").AssertJSONPath("data.queues.0.pending", 1).
		AssertJSONPath("data.queues.0.delayed", 1).AssertJSONPath("data.queues.0.reserved", 0).
		AssertJSONPath("data.cache_available", true).AssertJSONCount("data.history", 1).
		AssertJSONPath("data.history.0.pending", 1)
	worker, err := queue.From(ctx).Worker("database")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []queue.Outcome{queue.Retrying, queue.Failed} {
		job, err := worker.Reserve(ctx, []string{"reports"})
		if err != nil || job == nil {
			t.Fatalf("reserve: %v", err)
		}
		m.GetJSON(queuesURL).AssertOK().AssertJSONPath("data.queues.0.pending", 0).AssertJSONPath("data.queues.0.reserved", 1)
		result, err := worker.Process(ctx, job)
		if err != nil || result.Outcome != want {
			t.Fatalf("process: %+v, %v", result, err)
		}
		if err := c.Tick("monitor.queue.worker"); err != nil {
			t.Fatal(err)
		}
	}
	if err := metrics.Sample(ctx); err != nil {
		t.Fatal(err)
	}
	m.GetJSON(queuesURL).AssertOK().AssertJSONCount("data.history", 1).
		AssertJSONPath("data.history.0.attempts", 2).AssertJSONPath("data.history.0.pending", 0).
		AssertJSONPath("data.history.0.failed", 1).AssertJSONPath("data.history.0.retried", 1)
	rows := m.GetJSON(failuresURL+"?size=1").AssertOK().AssertJSONPath("total", 1).
		AssertJSONPath("data.0.job_id", string(id)).AssertJSONMissingPath("data.0.can_retry").
		AssertJSONPath("data.0.reason", "任务执行超时").AssertDontSee("secret-value").AssertDontSee("private-error").
		AssertJSONMissingPath("data.0.payload").AssertJSONMissingPath("data.0.error").
		JSON[failurePage]().Data
	m.PostJSON(failuresURL+"/"+rows[0].ID+"/retries", nil).AssertNotFound()
	m.GetJSON(failuresURL).AssertOK().AssertJSONPath("total", 1)
	m.GetJSON(queuesURL).AssertOK().AssertJSONPath("data.queues.0.pending", 0).AssertJSONPath("data.history.0.retried", 1)
}

type interleavedStore struct {
	cache.Store
	afterRead func()
}

func (s *interleavedStore) Get(ctx context.Context, key string) ([]byte, error) {
	raw, err := s.Store.Get(ctx, key)
	if run := s.afterRead; run != nil {
		s.afterRead = nil
		run()
	}
	return raw, err
}

func TestQueueConcurrentFlush(t *testing.T) {
	store := &interleavedStore{Store: cache.NewMemoryStore()}
	opts := laravel.Options{Register: func(app *laravel.Registrar) error {
		app.CacheStore("interleaved", store)
		return nil
	}}
	c := laraveltest.New(t, opts, laraveltest.Env(map[string]string{
		"DATABASE_URL": "", "QUEUE_CONNECTION": "sync", "CACHE_STORE": "interleaved",
	}))
	c.TravelTo(c.Now().UTC().Truncate(time.Hour))
	ctx := c.Context()
	var first, second metrics.Collector
	for i := range 3 {
		if err := first.Record(ctx, queue.JobProcessed{Outcome: queue.Succeeded}); err != nil {
			t.Fatal(err)
		}
		if err := second.Record(ctx, queue.JobProcessed{Outcome: queue.Failed}); err != nil {
			t.Fatal(err)
		}
		// A slow writer resumes with a stale read after another worker has flushed.
		store.afterRead = func() {
			c.Travel(12 * time.Second)
			if err := second.Tick(ctx); err != nil {
				t.Fatal(err)
			}
		}
		if err := first.Tick(ctx); err != nil {
			t.Fatal(err)
		}
		points := metrics.Read(ctx).History
		if len(points) != i+1 || points[i].Attempts != 2 || points[i].Succeeded != 1 || points[i].Failed != 1 {
			t.Fatalf("concurrent flush: %+v", points)
		}
		c.Travel(time.Minute)
	}
}

func TestQueueWorkerHeartbeat(t *testing.T) {
	c, m := queueClient(t, map[string]string{"QUEUE_CONNECTION": "database", "CACHE_STORE": "database"})
	if _, err := queue.OnQueue("reports").Dispatch(c.Context(), reportJob{}); err != nil {
		t.Fatal(err)
	}
	c.Command("queue:work --queue=reports,default --stop-when-empty").AssertSuccessful()
	m.GetJSON(queuesURL).AssertOK().AssertJSONCount("data.workers", 1).
		AssertJSONPath("data.workers.0.queues.0", "reports").AssertJSONCount("data.queues", 2).
		AssertJSONPath("data.queues.1.queue", "reports").AssertJSONPath("data.history.0.succeeded", 1)
	c.Travel(time.Minute)
	m.GetJSON(queuesURL).AssertOK().AssertJSONCount("data.workers", 0).AssertJSONCount("data.queues", 2)
	c.Travel(24 * time.Hour)
	s := metrics.Read(c.Context())
	if len(s.Queues) != 1 || len(s.History) != 0 {
		t.Fatalf("expired metrics: %+v", s)
	}
}

func TestQueueShowsFailedExcelJob(t *testing.T) {
	c, m := queueClient(t, map[string]string{"QUEUE_CONNECTION": "database", "CACHE_STORE": "database"})
	if _, err := queue.Dispatch(c.Context(), exceltask.RunTask{TaskID: 42}); err != nil {
		t.Fatal(err)
	}
	c.Command("queue:work --stop-when-empty").AssertSuccessful()
	m.GetJSON(failuresURL).AssertOK().AssertJSONPath("total", 1).
		AssertJSONPath("data.0.name", "go.catchadmin.com/catchadmin/exceltask.RunTask").
		AssertJSONMissingPath("data.0.payload").AssertJSONMissingPath("data.0.error")
}

func TestQueueIdleSamples(t *testing.T) {
	c, _ := queueClient(t, map[string]string{"QUEUE_CONNECTION": "database", "CACHE_STORE": "database"})
	ctx := c.Context()
	for i := range 5 {
		c.Travel(time.Minute)
		switch i {
		case 2:
			if _, err := queue.Dispatch(ctx, reportJob{}); err != nil {
				t.Fatal(err)
			}
		case 3:
			c.Command("queue:work --stop-when-empty").AssertSuccessful()
		}
		if err := metrics.Sample(ctx); err != nil {
			t.Fatal(err)
		}
	}
	points := metrics.Read(ctx).History
	if len(points) != 3 || *points[0].Pending != 0 || *points[1].Pending != 1 || *points[2].Pending != 0 || points[2].Succeeded != 1 {
		t.Fatalf("idle, pending, idle: %+v", points)
	}
}

func TestQueueWithoutCounts(t *testing.T) {
	_, m := queueClient(t, map[string]string{"QUEUE_CONNECTION": "sync", "CACHE_STORE": "memory"})
	m.GetJSON(queuesURL).AssertOK().AssertJSONPath("data.queues.0.status", "unsupported").AssertJSONPath("data.queues.0.pending", nil)
}

func TestQueueWithoutSharedCache(t *testing.T) {
	c, m := queueClient(t, map[string]string{"QUEUE_CONNECTION": "database", "CACHE_STORE": "memory"})
	m.GetJSON(queuesURL).AssertOK().AssertJSONPath("data.queues.0.status", "ok").AssertJSONPath("data.queues.0.pending", 0).
		AssertJSONPath("data.cache_available", false).AssertJSONCount("data.workers", 0).AssertJSONCount("data.history", 0)
	if _, err := queue.Dispatch(c.Context(), reportJob{Token: "test"}); err != nil {
		t.Fatal(err)
	}
	c.Command("queue:work --stop-when-empty").AssertSuccessful()
	m.GetJSON(failuresURL).AssertOK().AssertJSONPath("data.0.reason", "任务执行超时").AssertDontSee("private-error")
}

func TestQueueRedis(t *testing.T) {
	server := os.Getenv("LARAVEL_TEST_REDIS_URL")
	if server == "" {
		t.Skip("LARAVEL_TEST_REDIS_URL isn't set")
	}
	name := "reports-" + queue.NewID()
	c, m := queueClient(t, map[string]string{"REDIS_URL": server, "QUEUE_CONNECTION": "redis", "REDIS_QUEUE": name, "CACHE_STORE": "redis", "CACHE_PREFIX": name + "_"})
	ctx := c.Context()
	if _, err := queue.Dispatch(ctx, reportJob{}); err != nil {
		t.Fatal(err)
	}
	if err := metrics.Sample(ctx); err != nil {
		t.Fatal(err)
	}
	s := metrics.Read(ctx)
	if len(s.Queues) != 1 || s.Queues[0].Connection != "redis" || s.Queues[0].Status != "ok" || *s.Queues[0].Pending != 1 {
		t.Fatalf("redis depth: %+v", s)
	}
	c.Command("queue:work --stop-when-empty").AssertSuccessful()
	s = metrics.Read(ctx)
	if len(s.History) != 1 || s.History[0].Succeeded != 1 || *s.History[0].Pending != 1 || *s.Queues[0].Pending != 0 {
		t.Fatalf("redis metrics: %+v", s)
	}

	c.Travel(time.Minute)
	var workers sync.WaitGroup
	for _, outcome := range []queue.Outcome{queue.Succeeded, queue.Released, queue.Retrying, queue.Failed} {
		workers.Go(func() {
			var collector metrics.Collector
			if err := collector.Record(ctx, queue.JobProcessed{Outcome: outcome, Duration: 5 * time.Millisecond}); err != nil {
				t.Error(err)
			}
			for range 2 {
				if err := collector.Tick(ctx); err != nil {
					t.Error(err)
				}
			}
		})
	}
	workers.Wait()
	points := metrics.Read(ctx).History
	if len(points) != 2 {
		t.Fatalf("expected two minutes: %+v", points)
	}
	p := points[1]
	if p.Attempts != 4 || p.Succeeded != 1 || p.Retried != 1 || p.Failed != 1 || p.DurationMS != 20 || p.MaxDurationMS != 5 || p.Pending != nil {
		t.Fatalf("concurrent worker totals: %+v", p)
	}

	if _, err := queue.Dispatch(ctx, reportJob{Token: "test"}); err != nil {
		t.Fatal(err)
	}
	c.Command("queue:work --stop-when-empty").AssertSuccessful()
	m.GetJSON(failuresURL).AssertOK().AssertJSONPath("total", 1).
		AssertJSONPath("data.0.connection", "redis").AssertJSONPath("data.0.queue", name).
		AssertJSONPath("data.0.reason", "任务执行超时").AssertJSONMissingPath("data.0.can_retry")
	m.GetJSON(queuesURL).AssertOK().AssertJSONPath("data.queues.0.pending", 0).
		AssertJSONPath("data.history.1.retried", 2).AssertJSONPath("data.history.1.failed", 2)
}
