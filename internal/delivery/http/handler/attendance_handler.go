package handler

import (
	"net/http"
	"strconv"
	"time"

	"attendance-system/internal/domain"
	"attendance-system/internal/usecase"
	apperrors "attendance-system/pkg/errors"
	"attendance-system/pkg/response"

	"github.com/labstack/echo/v4"
)

type AttendanceHandler struct {
	attendanceUsecase usecase.AttendanceUsecase
}

func NewAttendanceHandler(attendanceUC usecase.AttendanceUsecase) *AttendanceHandler {
	return &AttendanceHandler{
		attendanceUsecase: attendanceUC,
	}
}

func (h *AttendanceHandler) Create(c echo.Context) error {

	authenticatedUserID, ok := c.Get("user_id").(int64)
	if !ok {
		return response.Unauthorized(c, "Create attendance failed", apperrors.ErrUnauthorized)
	}

	attendance := &domain.Attendance{
		UserID:    authenticatedUserID,
		CheckIn:   time.Now(),
	}

	if err := h.attendanceUsecase.Create(c.Request().Context(), attendance); err != nil {
		return response.InternalServerError(c, "Create attendance failed", apperrors.ErrCreateAttendance)
	}

	return response.Success(c, http.StatusCreated, apperrors.MsgAttendanceCreated, attendance)
}

func (h *AttendanceHandler) CheckOut(c echo.Context) error {
	
	userIDValue := c.Get("user_id")
    userID, ok := userIDValue.(int64)
    if !ok {
        return echo.NewHTTPError(http.StatusUnauthorized, apperrors.ErrUnauthorized)
    }

	if err := h.attendanceUsecase.CheckOut(c.Request().Context(), userID); err != nil {
		return response.InternalServerError(c, "Checkout failed", apperrors.ErrUpdateCheckout)
	}

	return response.Success(c, http.StatusOK, apperrors.MsgCheckoutSuccess, map[string]interface{}{
		"checked_out_at": time.Now(),
	})
}

func (h *AttendanceHandler) Delete(c echo.Context) error {
	
	attendanceIDParam := c.Param("id")
	attendanceID, err := strconv.ParseInt(attendanceIDParam, 10, 64)
	if err != nil {
		return response.BadRequest(c, "Delete attendance failed", apperrors.ErrInvalidAttendanceID)
	}

	if err := h.attendanceUsecase.Delete(c.Request().Context(), attendanceID); err != nil {
		return response.InternalServerError(c, "Delete attendance failed", apperrors.ErrDeleteAttendance)
	}

	return response.Success(c, http.StatusOK, apperrors.MsgAttendanceDeleted, nil)
}
