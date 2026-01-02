package handler

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/rs/zerolog"

    "github.com/wahliyudin/go-starter/internal/delivery/http/dto"
    "github.com/wahliyudin/go-starter/internal/delivery/http/middleware"
    "github.com/wahliyudin/go-starter/internal/delivery/http/response"
    "github.com/wahliyudin/go-starter/internal/domain/entity"
    "github.com/wahliyudin/go-starter/internal/domain/port"
    "github.com/wahliyudin/go-starter/internal/pkg/validator"
)

type AuthHandler struct {
    uc  port.AuthUsecase
    log zerolog.Logger
}

func NewAuthHandler(uc port.AuthUsecase, log zerolog.Logger) *AuthHandler {
    return &AuthHandler{uc: uc, log: log}
}

// Register godoc
// @Summary Register new user
// @Tags auth
// @Accept json
// @Produce json
// @Param payload body dto.RegisterRequest true "Register"
// @Success 201 {object} dto.UserResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 422 {object} response.ErrorResponse
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
    var req dto.RegisterRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        if fields := validator.FormatValidationErrors(err); fields != nil {
            response.ValidationError(c, fields)
            return
        }
        response.Error(c, http.StatusBadRequest, "bad_request", "invalid payload", nil)
        return
    }

    user, err := h.uc.Register(c.Request.Context(), port.RegisterInput{
        Email:    req.Email,
        Password: req.Password,
        FullName: req.FullName,
    })
    if err != nil {
        response.HandleError(c, err)
        return
    }

    response.JSON(c, http.StatusCreated, toUserResponse(user))
}

// Login godoc
// @Summary Login user
// @Tags auth
// @Accept json
// @Produce json
// @Param payload body dto.LoginRequest true "Login"
// @Success 200 {object} dto.AuthResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 422 {object} response.ErrorResponse
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
    var req dto.LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        if fields := validator.FormatValidationErrors(err); fields != nil {
            response.ValidationError(c, fields)
            return
        }
        response.Error(c, http.StatusBadRequest, "bad_request", "invalid payload", nil)
        return
    }

    token, err := h.uc.Login(c.Request.Context(), port.LoginInput{
        Email:    req.Email,
        Password: req.Password,
    })
    if err != nil {
        response.HandleError(c, err)
        return
    }

    response.JSON(c, http.StatusOK, dto.AuthResponse{AccessToken: token.AccessToken, ExpiresAt: token.ExpiresAt})
}

// Me godoc
// @Summary Get current user
// @Tags auth
// @Security BearerAuth
// @Produce json
// @Success 200 {object} dto.UserResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /me [get]
func (h *AuthHandler) Me(c *gin.Context) {
    val, ok := c.Get(middleware.UserIDKey)
    if !ok {
        response.Error(c, http.StatusUnauthorized, "unauthorized", "missing user", nil)
        return
    }
    userID, ok := val.(uint)
    if !ok {
        response.Error(c, http.StatusUnauthorized, "unauthorized", "invalid user", nil)
        return
    }

    user, err := h.uc.Me(c.Request.Context(), userID)
    if err != nil {
        response.HandleError(c, err)
        return
    }

    response.JSON(c, http.StatusOK, toUserResponse(user))
}

func toUserResponse(user *entity.User) dto.UserResponse {
    fullName := ""
    if user != nil {
        fullName = user.Profile.FullName
    }

    return dto.UserResponse{
        ID:        user.ID,
        Email:     user.Email,
        FullName:  fullName,
        CreatedAt: user.CreatedAt,
    }
}
