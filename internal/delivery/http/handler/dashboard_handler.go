package handler

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/rs/zerolog"

    "github.com/wahliyudin/go-starter/internal/delivery/http/dto"
    "github.com/wahliyudin/go-starter/internal/delivery/http/response"
    "github.com/wahliyudin/go-starter/internal/domain/port"
)

type DashboardHandler struct {
    uc  port.DashboardUsecase
    log zerolog.Logger
}

func NewDashboardHandler(uc port.DashboardUsecase, log zerolog.Logger) *DashboardHandler {
    return &DashboardHandler{uc: uc, log: log}
}

// Overview godoc
// @Summary Get dashboard overview
// @Tags dashboard
// @Security BearerAuth
// @Produce json
// @Success 200 {object} dto.DashboardResponse
// @Failure 503 {object} response.ErrorResponse
// @Router /dashboard [get]
func (h *DashboardHandler) Overview(c *gin.Context) {
    overview, err := h.uc.GetOverview(c.Request.Context())
    if err != nil {
        response.HandleError(c, err)
        return
    }

    resp := dto.DashboardResponse{
        UserCount:  overview.UserCount,
        OrderCount: overview.OrderCount,
        Degraded:   overview.Degraded,
        Errors:     overview.Errors,
        Generated:  overview.Generated,
    }

    response.JSON(c, http.StatusOK, resp)
}
