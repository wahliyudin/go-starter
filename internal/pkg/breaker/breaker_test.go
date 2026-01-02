package breaker

import (
    "context"
    "errors"
    "testing"
    "time"
)

func TestBreakerTransitions(t *testing.T) {
    b := New(Config{
        Enabled:          true,
        FailureThreshold: 2,
        SuccessThreshold: 1,
        OpenTimeout:      50 * time.Millisecond,
        HalfOpenMax:      1,
    }, nil)

    ctx := context.Background()

    fail := func(ctx context.Context) error {
        return errors.New("fail")
    }

    ok := func(ctx context.Context) error {
        return nil
    }

    for i := 0; i < 2; i++ {
        if err := b.Execute(ctx, fail); err == nil {
            t.Fatalf("expected error on failure %d", i)
        }
    }

    if b.State() != StateOpen {
        t.Fatalf("expected open state")
    }

    if err := b.Execute(ctx, ok); !errors.Is(err, ErrCircuitOpen) {
        t.Fatalf("expected circuit open error")
    }

    time.Sleep(60 * time.Millisecond)

    if err := b.Execute(ctx, ok); err != nil {
        t.Fatalf("expected success in half-open, got %v", err)
    }

    if b.State() != StateClosed {
        t.Fatalf("expected closed state")
    }
}
