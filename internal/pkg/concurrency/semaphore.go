package concurrency

import (
    "context"
    "time"
)

type SemaphoreObserver interface {
    ObserveSemaphoreWait(duration time.Duration)
    ObserveSemaphoreInFlight(inFlight int)
}

type Semaphore struct {
    ch       chan struct{}
    observer SemaphoreObserver
}

func NewSemaphore(limit int, observer SemaphoreObserver) *Semaphore {
    if limit <= 0 {
        limit = 1
    }
    return &Semaphore{ch: make(chan struct{}, limit), observer: observer}
}

func (s *Semaphore) Acquire(ctx context.Context) error {
    start := time.Now()
    select {
    case s.ch <- struct{}{}:
        if s.observer != nil {
            s.observer.ObserveSemaphoreWait(time.Since(start))
            s.observer.ObserveSemaphoreInFlight(len(s.ch))
        }
        return nil
    case <-ctx.Done():
        return ctx.Err()
    }
}

func (s *Semaphore) Release() {
    select {
    case <-s.ch:
    default:
    }

    if s.observer != nil {
        s.observer.ObserveSemaphoreInFlight(len(s.ch))
    }
}

func (s *Semaphore) WithPermit(ctx context.Context, fn func(context.Context) error) error {
    if err := s.Acquire(ctx); err != nil {
        return err
    }
    defer s.Release()
    return fn(ctx)
}
