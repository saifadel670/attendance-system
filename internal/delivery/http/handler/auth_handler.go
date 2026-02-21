package handler

import (
	"net/http"
	"time"

	"attendance-system/internal/config"
	"attendance-system/internal/domain"
	"attendance-system/internal/infrastructure/jwt"
	"attendance-system/internal/usecase"
	apperrors "attendance-system/pkg/errors"
	"attendance-system/pkg/response"
	"attendance-system/pkg/utils"

	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	UserUsecase       usecase.UserUsecase
	AttendanceUsecase usecase.AttendanceUsecase
}

func NewAuthHandler(userUC usecase.UserUsecase, attendanceUC usecase.AttendanceUsecase) *AuthHandler {
	return &AuthHandler{
		UserUsecase:       userUC,
		AttendanceUsecase: attendanceUC,
	}
}

func (h *AuthHandler) Register(c echo.Context) error {
	var req domain.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "Registration failed", apperrors.ErrInvalidRequest)
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return response.InternalServerError(c, "Registration failed", apperrors.ErrHashPassword)
	}

	user := &domain.User{
		Name:      req.Name,
		Email:     req.Email,
		Password:  hashedPassword,
	}

	if err := h.UserUsecase.Create(c.Request().Context(), user); err != nil {
		return response.InternalServerError(c, "Registration failed", apperrors.ErrCreateUser)
	}

	return response.Success(c, http.StatusCreated, apperrors.MsgUserRegistered, user)
}

func (h *AuthHandler) Login(c echo.Context, config config.JWTConfig) error {
	var req domain.LoginRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "Login failed", apperrors.ErrInvalidRequest)
	}

	user, err := h.UserUsecase.FindByEmail(c.Request().Context(), req.Email)
	if err != nil {
		return response.Unauthorized(c, "Login failed", apperrors.ErrInvalidCredentials)
	}

	if !utils.IsValidPassword(req.Password, user.Password) {
		return response.Unauthorized(c, "Login failed", apperrors.ErrInvalidCredentials)
	}

	token, err := jwt.GenerateToken(user.ID, config)
	if err != nil {
		return response.InternalServerError(c, "Login failed", apperrors.ErrGenerateToken)
	}

	// Auto-create attendance on login
	attendance := &domain.Attendance{
		UserID:    user.ID,
		CheckIn:   time.Now(),
	}

	if err := h.AttendanceUsecase.Create(c.Request().Context(), attendance); err != nil {
		return response.InternalServerError(c, "Login failed", apperrors.ErrCreateAttendance)
	}

	return response.Success(c, http.StatusOK, apperrors.MsgLoginSuccess, map[string]interface{}{
		"token": token,
		"user": user,
		"attendance": attendance,
	})
}
