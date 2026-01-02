package dto

import "time"

type DashboardResponse struct {
    UserCount  int64     `json:"user_count"`
    OrderCount int64     `json:"order_count"`
    Degraded   bool      `json:"degraded"`
    Errors     []string  `json:"errors,omitempty"`
    Generated  time.Time `json:"generated_at"`
}
