package concurrency

import (
    "context"
    "sync"
    "sync/atomic"
    "testing"
    "time"
)

func TestSemaphoreMaxConcurrency(t *testing.T) {
    sem := NewSemaphore(2, nil)

    var current int32
    var max int32

    wg := sync.WaitGroup{}
    for i := 0; i < 5; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            if err := sem.Acquire(context.Background()); err != nil {
                t.Errorf("acquire error: %v", err)
                return
            }

            c := atomic.AddInt32(&current, 1)
            for {
                m := atomic.LoadInt32(&max)
                if c > m {
                    if atomic.CompareAndSwapInt32(&max, m, c) {
                        break
                    }
                    continue
                }
                break
            }

            time.Sleep(20 * time.Millisecond)
            atomic.AddInt32(&current, -1)
            sem.Release()
        }()
    }

    wg.Wait()

    if max > 2 {
        t.Fatalf("expected max <= 2, got %d", max)
    }
}
