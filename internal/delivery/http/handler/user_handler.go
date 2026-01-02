package handler

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
    "github.com/rs/zerolog"

    "github.com/wahliyudin/go-starter/internal/delivery/http/response"
    "github.com/wahliyudin/go-starter/internal/domain/port"
)

type UserHandler struct {
    uc  port.UserUsecase
    log zerolog.Logger
}

func NewUserHandler(uc port.UserUsecase, log zerolog.Logger) *UserHandler {
    return &UserHandler{uc: uc, log: log}
}

// GetByID godoc
// @Summary Get user by id
// @Tags users
// @Security BearerAuth
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} dto.UserResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /users/{id} [get]
func (h *UserHandler) GetByID(c *gin.Context) {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil || id <= 0 {
        response.Error(c, http.StatusBadRequest, "bad_request", "invalid id", nil)
        return
    }

    user, err := h.uc.GetByID(c.Request.Context(), uint(id))
    if err != nil {
        response.HandleError(c, err)
        return
    }

    response.JSON(c, http.StatusOK, toUserResponse(user))
}
