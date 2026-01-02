package usecase

import (
    "context"
    "fmt"
    "sync"
    "time"

    "github.com/rs/zerolog"

    "github.com/wahliyudin/go-starter/internal/domain/port"
    "github.com/wahliyudin/go-starter/internal/pkg/breaker"
    "github.com/wahliyudin/go-starter/internal/pkg/concurrency"
    "github.com/wahliyudin/go-starter/internal/pkg/metrics"
)

type DashboardUsecase struct {
    users       port.UserRepository
    orders      port.OrderRepository
    sem         *concurrency.Semaphore
    retryPolicy concurrency.RetryPolicy
    breaker     *breaker.Breaker
    metrics     *metrics.Metrics
    timeout     time.Duration
    log         zerolog.Logger
}

func NewDashboardUsecase(
    users port.UserRepository,
    orders port.OrderRepository,
    sem *concurrency.Semaphore,
    retryPolicy concurrency.RetryPolicy,
    br *breaker.Breaker,
    metrics *metrics.Metrics,
    timeout time.Duration,
    log zerolog.Logger,
) *DashboardUsecase {
    return &DashboardUsecase{
        users:       users,
        orders:      orders,
        sem:         sem,
        retryPolicy: retryPolicy,
        breaker:     br,
        metrics:     metrics,
        timeout:     timeout,
        log:         log,
    }
}

func (u *DashboardUsecase) GetOverview(ctx context.Context) (port.DashboardOverview, error) {
    ctx, cancel := context.WithTimeout(ctx, u.timeout)
    defer cancel()

    type result struct {
        key   string
        value int64
        err   error
    }

    resCh := make(chan result, 2)
    var wg sync.WaitGroup

    run := func(key string, fn func(context.Context) (int64, error)) {
        wg.Add(1)
        go func() {
            defer wg.Done()

            val, err := concurrency.WithLimitAndRetry(ctx, u.sem, u.retryPolicy, func(ctx context.Context) (int64, error) {
                var out int64
                err := u.breaker.Execute(ctx, func(ctx context.Context) error {
                    var callErr error
                    out, callErr = fn(ctx)
                    return callErr
                })
                return out, err
            })

            select {
            case resCh <- result{key: key, value: val, err: err}:
            case <-ctx.Done():
            }
        }()
    }

    run("users", u.users.Count)
    run("orders", u.orders.Count)

    go func() {
        wg.Wait()
        close(resCh)
    }()

    overview := port.DashboardOverview{Generated: time.Now()}
    var errs []string

    for res := range resCh {
        if res.err != nil {
            errs = append(errs, fmt.Sprintf("%s: %v", res.key, res.err))
            cancel()
            continue
        }

        switch res.key {
        case "users":
            overview.UserCount = res.value
        case "orders":
            overview.OrderCount = res.value
        }
    }

    if len(errs) > 0 {
        overview.Degraded = true
        overview.Errors = errs
    }

    return overview, nil
}
