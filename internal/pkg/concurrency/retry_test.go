package concurrency

import (
    "context"
    "errors"
    "testing"
    "time"
)

func TestRetryAttempts(t *testing.T) {
    attempts := 0
    retryErr := errors.New("retryable")

    policy := RetryPolicy{
        Attempts:    3,
        BaseBackoff: 1 * time.Millisecond,
        MaxBackoff:  2 * time.Millisecond,
        IsRetryable: func(err error) bool { return err == retryErr },
    }

    err := Retry(context.Background(), policy, func(ctx context.Context) error {
        attempts++
        return retryErr
    })

    if err == nil {
        t.Fatalf("expected error")
    }
    if attempts != 3 {
        t.Fatalf("expected 3 attempts, got %d", attempts)
    }
}

func TestRetryStopsOnSuccess(t *testing.T) {
    attempts := 0
    retryErr := errors.New("retryable")

    policy := RetryPolicy{
        Attempts:    3,
        BaseBackoff: 1 * time.Millisecond,
        MaxBackoff:  2 * time.Millisecond,
        IsRetryable: func(err error) bool { return err == retryErr },
    }

    err := Retry(context.Background(), policy, func(ctx context.Context) error {
        attempts++
        if attempts < 2 {
            return retryErr
        }
        return nil
    })

    if err != nil {
        t.Fatalf("expected nil error, got %v", err)
    }
    if attempts != 2 {
        t.Fatalf("expected 2 attempts, got %d", attempts)
    }
}
