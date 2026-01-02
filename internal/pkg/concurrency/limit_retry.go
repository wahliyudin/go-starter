package concurrency

import "context"

func WithLimitAndRetry[T any](ctx context.Context, sem *Semaphore, policy RetryPolicy, fn func(context.Context) (T, error)) (T, error) {
    var zero T
    var result T

    err := Retry(ctx, policy, func(ctx context.Context) error {
        if sem != nil {
            if err := sem.Acquire(ctx); err != nil {
                return err
            }
            defer sem.Release()
        }

        val, err := fn(ctx)
        if err != nil {
            return err
        }
        result = val
        return nil
    })

    if err != nil {
        return zero, err
    }

    return result, nil
}
