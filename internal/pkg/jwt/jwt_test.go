package jwt

import (
    "testing"
    "time"
)

func TestJWTGenerateParse(t *testing.T) {
    mgr := New("secret", time.Minute)
    token, _, err := mgr.Generate(42)
    if err != nil {
        t.Fatalf("generate error: %v", err)
    }

    id, err := mgr.Parse(token)
    if err != nil {
        t.Fatalf("parse error: %v", err)
    }
    if id != 42 {
        t.Fatalf("expected 42, got %d", id)
    }
}

func TestJWTExpired(t *testing.T) {
    mgr := New("secret", 10*time.Millisecond)
    token, _, err := mgr.Generate(1)
    if err != nil {
        t.Fatalf("generate error: %v", err)
    }

    time.Sleep(20 * time.Millisecond)

    if _, err := mgr.Parse(token); err == nil {
        t.Fatalf("expected expired token error")
    }
}
