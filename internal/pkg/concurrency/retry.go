package concurrency

import (
    "context"
    "errors"
    "math"
    "math/rand"
    "time"
)

type RetryObserver interface {
    ObserveRetry(attempt int, err error)
}

type RetryPolicy struct {
    Attempts    int
    BaseBackoff time.Duration
    MaxBackoff  time.Duration
    Jitter      time.Duration
    IsRetryable func(error) bool
    Observer    RetryObserver
}

func DefaultRetryable(err error) bool {
    if err == nil {
        return false
    }
    if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
        return false
    }

    type temporary interface {
        Temporary() bool
    }
    if t, ok := err.(temporary); ok {
        return t.Temporary()
    }

    return true
}

func Retry(ctx context.Context, policy RetryPolicy, fn func(context.Context) error) error {
    if policy.Attempts <= 0 {
        policy.Attempts = 1
    }
    if policy.IsRetryable == nil {
        policy.IsRetryable = DefaultRetryable
    }

    for attempt := 1; attempt <= policy.Attempts; attempt++ {
        err := fn(ctx)
        if policy.Observer != nil {
            policy.Observer.ObserveRetry(attempt, err)
        }
        if err == nil {
            return nil
        }
        if !policy.IsRetryable(err) || attempt == policy.Attempts {
            return err
        }

        backoff := computeBackoff(attempt, policy)
        if backoff <= 0 {
            continue
        }

        timer := time.NewTimer(backoff)
        select {
        case <-ctx.Done():
            timer.Stop()
            return ctx.Err()
        case <-timer.C:
        }
    }

    return nil
}

func computeBackoff(attempt int, policy RetryPolicy) time.Duration {
    if policy.BaseBackoff <= 0 {
        return 0
    }

    mult := math.Pow(2, float64(attempt-1))
    next := time.Duration(float64(policy.BaseBackoff) * mult)

    if policy.MaxBackoff > 0 && next > policy.MaxBackoff {
        next = policy.MaxBackoff
    }

    if policy.Jitter > 0 {
        jitter := time.Duration(rand.Int63n(int64(policy.Jitter)))
        next += jitter
    }

    return next
}
