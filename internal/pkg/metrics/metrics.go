package metrics

import (
    "errors"
    "strconv"
    "time"

    "github.com/prometheus/client_golang/prometheus"

    "github.com/wahliyudin/go-starter/internal/pkg/breaker"
)

type Metrics struct {
    enabled bool

    httpRequests  *prometheus.CounterVec
    httpDuration  *prometheus.HistogramVec
    semaphoreInFlight prometheus.Gauge
    semaphoreWait prometheus.Histogram
    retryAttempts *prometheus.CounterVec
    breakerState  *prometheus.GaugeVec
    breakerRequests *prometheus.CounterVec
}

func New(enabled bool) *Metrics {
    m := &Metrics{enabled: enabled}
    if !enabled {
        return m
    }

    m.httpRequests = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total number of HTTP requests",
        },
        []string{"method", "path", "status"},
    )

    m.httpDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "http_request_duration_seconds",
            Help:    "HTTP request duration in seconds",
            Buckets: prometheus.DefBuckets,
        },
        []string{"method", "path", "status"},
    )

    m.semaphoreInFlight = prometheus.NewGauge(
        prometheus.GaugeOpts{
            Name: "semaphore_in_flight",
            Help: "Current semaphore in-flight count",
        },
    )

    m.semaphoreWait = prometheus.NewHistogram(
        prometheus.HistogramOpts{
            Name:    "semaphore_wait_seconds",
            Help:    "Semaphore wait time in seconds",
            Buckets: prometheus.DefBuckets,
        },
    )

    m.retryAttempts = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "retry_attempts_total",
            Help: "Total number of retry attempts",
        },
        []string{"result"},
    )

    m.breakerState = prometheus.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "breaker_state",
            Help: "Circuit breaker current state",
        },
        []string{"state"},
    )

    m.breakerRequests = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "breaker_requests_total",
            Help: "Total number of circuit breaker requests",
        },
        []string{"state", "result"},
    )

    prometheus.MustRegister(
        m.httpRequests,
        m.httpDuration,
        m.semaphoreInFlight,
        m.semaphoreWait,
        m.retryAttempts,
        m.breakerState,
        m.breakerRequests,
    )

    m.breakerState.WithLabelValues(breaker.StateClosed.String()).Set(1)

    return m
}

func (m *Metrics) ObserveHTTP(method, path string, status int, duration time.Duration) {
    if !m.enabled {
        return
    }
    statusLabel := strconv.Itoa(status)
    m.httpRequests.WithLabelValues(method, path, statusLabel).Inc()
    m.httpDuration.WithLabelValues(method, path, statusLabel).Observe(duration.Seconds())
}

func (m *Metrics) ObserveSemaphoreWait(duration time.Duration) {
    if !m.enabled {
        return
    }
    m.semaphoreWait.Observe(duration.Seconds())
}

func (m *Metrics) ObserveSemaphoreInFlight(inFlight int) {
    if !m.enabled {
        return
    }
    m.semaphoreInFlight.Set(float64(inFlight))
}

func (m *Metrics) ObserveRetry(attempt int, err error) {
    if !m.enabled {
        return
    }
    result := "success"
    if err != nil {
        result = "error"
    }
    m.retryAttempts.WithLabelValues(result).Inc()
}

func (m *Metrics) ObserveStateChange(prev, next breaker.State) {
    if !m.enabled {
        return
    }
    m.breakerState.WithLabelValues(prev.String()).Set(0)
    m.breakerState.WithLabelValues(next.String()).Set(1)
}

func (m *Metrics) ObserveResult(state breaker.State, err error) {
    if !m.enabled {
        return
    }
    result := "success"
    if err != nil {
        if errors.Is(err, breaker.ErrCircuitOpen) {
            result = "open"
        } else {
            result = "error"
        }
    }
    m.breakerRequests.WithLabelValues(state.String(), result).Inc()
}
