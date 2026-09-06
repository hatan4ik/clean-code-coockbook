package core

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestWorkerPoolProcessesQueuedWorkAndStopsSafely(t *testing.T) {
	delivered := make(chan EmailJob, 1)
	pool, err := NewWorkerPool(1, 1, EmailSenderFunc(func(_ context.Context, job EmailJob) error {
		delivered <- job
		return nil
	}))
	if err != nil {
		t.Fatalf("create worker pool: %v", err)
	}
	if err := pool.Start(context.Background()); err != nil {
		t.Fatalf("start worker pool: %v", err)
	}
	if err := pool.Enqueue(context.Background(), EmailJob{Email: "user@example.com"}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}

	select {
	case job := <-delivered:
		if job.Email != "user@example.com" {
			t.Fatalf("email = %q", job.Email)
		}
	case <-time.After(time.Second):
		t.Fatal("email job was not processed")
	}

	pool.Stop()
	pool.Stop()
	if err := pool.Enqueue(context.Background(), EmailJob{}); !errors.Is(err, ErrWorkerPoolStopped) {
		t.Fatalf("enqueue error = %v, want stopped", err)
	}
}

func TestWorkerPoolRejectsInvalidDependencies(t *testing.T) {
	if _, err := NewWorkerPool(0, 1, EmailSenderFunc(func(context.Context, EmailJob) error { return nil })); err == nil {
		t.Fatal("expected invalid worker count error")
	}
}
