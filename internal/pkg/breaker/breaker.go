package breaker

import (
    "context"
    "errors"
    "sync"
    "time"
)

type State int

const (
    StateClosed State = iota
    StateOpen
    StateHalfOpen
)

func (s State) String() string {
    switch s {
    case StateClosed:
        return "closed"
    case StateOpen:
        return "open"
    case StateHalfOpen:
        return "half_open"
    default:
        return "unknown"
    }
}

var ErrCircuitOpen = errors.New("circuit open")

type Observer interface {
    ObserveStateChange(prev, next State)
    ObserveResult(state State, err error)
}

type Config struct {
    Enabled          bool
    FailureThreshold int
    SuccessThreshold int
    OpenTimeout      time.Duration
    HalfOpenMax      int
}

type Breaker struct {
    mu              sync.Mutex
    cfg             Config
    state           State
    failures        int
    successes       int
    openedAt        time.Time
    halfOpenInFlight int
    observer        Observer
}

func New(cfg Config, observer Observer) *Breaker {
    if cfg.FailureThreshold <= 0 {
        cfg.FailureThreshold = 5
    }
    if cfg.SuccessThreshold <= 0 {
        cfg.SuccessThreshold = 1
    }
    if cfg.OpenTimeout <= 0 {
        cfg.OpenTimeout = 5 * time.Second
    }
    if cfg.HalfOpenMax <= 0 {
        cfg.HalfOpenMax = 1
    }

    return &Breaker{
        cfg:      cfg,
        state:    StateClosed,
        observer: observer,
    }
}

func (b *Breaker) State() State {
    b.mu.Lock()
    defer b.mu.Unlock()
    return b.state
}

func (b *Breaker) Execute(ctx context.Context, fn func(context.Context) error) error {
    if err := b.beforeRequest(); err != nil {
        if b.observer != nil {
            b.observer.ObserveResult(StateOpen, err)
        }
        return err
    }

    err := fn(ctx)
    b.afterRequest(err)
    return err
}

func (b *Breaker) beforeRequest() error {
    if !b.cfg.Enabled {
        return nil
    }

    b.mu.Lock()
    defer b.mu.Unlock()

    now := time.Now()
    if b.state == StateOpen {
        if now.Sub(b.openedAt) < b.cfg.OpenTimeout {
            return ErrCircuitOpen
        }
        b.transitionLocked(StateHalfOpen)
        b.successes = 0
        b.failures = 0
        b.halfOpenInFlight = 0
    }

    if b.state == StateHalfOpen {
        if b.halfOpenInFlight >= b.cfg.HalfOpenMax {
            return ErrCircuitOpen
        }
        b.halfOpenInFlight++
    }

    return nil
}

func (b *Breaker) afterRequest(err error) {
    if !b.cfg.Enabled {
        return
    }

    b.mu.Lock()
    defer b.mu.Unlock()

    if b.state == StateHalfOpen && b.halfOpenInFlight > 0 {
        b.halfOpenInFlight--
    }

    switch b.state {
    case StateClosed:
        if err != nil {
            b.failures++
            if b.failures >= b.cfg.FailureThreshold {
                b.openedAt = time.Now()
                b.transitionLocked(StateOpen)
            }
        } else {
            b.failures = 0
        }
    case StateHalfOpen:
        if err != nil {
            b.openedAt = time.Now()
            b.transitionLocked(StateOpen)
        } else {
            b.successes++
            if b.successes >= b.cfg.SuccessThreshold {
                b.transitionLocked(StateClosed)
                b.failures = 0
                b.successes = 0
            }
        }
    }

    if b.observer != nil {
        b.observer.ObserveResult(b.state, err)
    }
}

func (b *Breaker) transitionLocked(next State) {
    if b.state == next {
        return
    }
    prev := b.state
    b.state = next
    if b.observer != nil {
        b.observer.ObserveStateChange(prev, next)
    }
}
