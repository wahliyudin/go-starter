package handler

import (
    "context"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/rs/zerolog"

    "github.com/wahliyudin/go-starter/internal/delivery/http/dto"
    "github.com/wahliyudin/go-starter/internal/domain/port"
)

type fakeDashboardUsecase struct {
    resp port.DashboardOverview
    err  error
}

func (f fakeDashboardUsecase) GetOverview(ctx context.Context) (port.DashboardOverview, error) {
    return f.resp, f.err
}

func TestDashboardHandler(t *testing.T) {
    gin.SetMode(gin.TestMode)

    expected := port.DashboardOverview{
        UserCount:  10,
        OrderCount: 5,
        Generated:  time.Now(),
    }

    h := NewDashboardHandler(fakeDashboardUsecase{resp: expected}, zerolog.Nop())

    r := gin.New()
    r.GET("/dashboard", h.Overview)

    req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
    w := httptest.NewRecorder()

    r.ServeHTTP(w, req)

    if w.Code != http.StatusOK {
        t.Fatalf("expected status 200, got %d", w.Code)
    }

    var resp dto.DashboardResponse
    if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
        t.Fatalf("decode error: %v", err)
    }

    if resp.UserCount != expected.UserCount || resp.OrderCount != expected.OrderCount {
        t.Fatalf("unexpected response")
    }
}
