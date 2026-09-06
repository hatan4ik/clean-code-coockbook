package core

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrWorkerPoolStarted = errors.New("worker pool already started")
	ErrWorkerPoolStopped = errors.New("worker pool is stopped")
	ErrEmailQueueFull    = errors.New("email queue is full")
)

// EmailJob represents a delivery request.
type EmailJob struct {
	Email string
	Body  string
}

// EmailSender is an infrastructure port. The worker owns scheduling; adapters
// own the actual email provider call.
type EmailSender interface {
	Send(ctx context.Context, job EmailJob) error
}

// EmailSenderFunc adapts a function for small composition roots and tests.
type EmailSenderFunc func(context.Context, EmailJob) error

func (function EmailSenderFunc) Send(ctx context.Context, job EmailJob) error {
	return function(ctx, job)
}

// WorkerPool provides bounded asynchronous email delivery. Its queue is kept
// private so callers cannot send after shutdown or close it accidentally.
type WorkerPool struct {
	jobs    chan EmailJob
	workers int
	sender  EmailSender

	mu      sync.Mutex
	started bool
	stopped bool
	wg      sync.WaitGroup
}

func NewWorkerPool(workers, bufferSize int, sender EmailSender) (*WorkerPool, error) {
	if workers < 1 || bufferSize < 1 || sender == nil {
		return nil, errors.New("workers, buffer size, and sender must be provided")
	}
	return &WorkerPool{
		jobs:    make(chan EmailJob, bufferSize),
		workers: workers,
		sender:  sender,
	}, nil
}

// Start begins exactly one set of workers using the supplied cancellation root.
func (wp *WorkerPool) Start(ctx context.Context) error {
	wp.mu.Lock()
	defer wp.mu.Unlock()
	if wp.stopped {
		return ErrWorkerPoolStopped
	}
	if wp.started {
		return ErrWorkerPoolStarted
	}
	wp.started = true

	for range wp.workers {
		wp.wg.Add(1)
		go func() {
			defer wp.wg.Done()
			for job := range wp.jobs {
				_ = wp.sender.Send(ctx, job)
			}
		}()
	}
	return nil
}

// Enqueue never blocks an HTTP request. Callers can record queue saturation and
// use an outbox when delivery must be guaranteed.
func (wp *WorkerPool) Enqueue(_ context.Context, job EmailJob) error {
	wp.mu.Lock()
	defer wp.mu.Unlock()
	if !wp.started || wp.stopped {
		return ErrWorkerPoolStopped
	}
	select {
	case wp.jobs <- job:
		return nil
	default:
		return ErrEmailQueueFull
	}
}

// Stop rejects new jobs, drains the existing bounded queue, and waits for all
// worker goroutines. It is safe to call more than once.
func (wp *WorkerPool) Stop() {
	wp.mu.Lock()
	if wp.stopped {
		wp.mu.Unlock()
		return
	}
	wp.stopped = true
	if wp.started {
		close(wp.jobs)
	}
	wp.mu.Unlock()

	wp.wg.Wait()
}
