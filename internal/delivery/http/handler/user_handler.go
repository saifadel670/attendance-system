package handler

import (
	"net/http"
	"strconv"

	"attendance-system/internal/usecase"
	apperrors "attendance-system/pkg/errors"
	"attendance-system/pkg/response"

	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	userUsecase usecase.UserUsecase
}

func NewUserHandler(userUC usecase.UserUsecase) *UserHandler {
	return &UserHandler{
		userUsecase: userUC,
	}
}

func (h *UserHandler) Delete(c echo.Context) error {
	userIDParam := c.Param("id")
	userID, err := strconv.ParseInt(userIDParam, 10, 64)
	if err != nil {
		return response.BadRequest(c, "Delete user failed", apperrors.ErrInvalidUserID)
	}

	authenticatedUserID, ok := c.Get("user_id").(int64)
	if !ok {
		return response.Unauthorized(c, "Delete user failed", apperrors.ErrUnauthorized)
	}

	if authenticatedUserID != userID {
		return response.Forbidden(c, "Delete user failed", apperrors.ErrUnauthorizedDelete)
	}

	if err := h.userUsecase.Delete(c.Request().Context(), userID); err != nil {
		return response.InternalServerError(c, "Delete user failed", apperrors.ErrDeleteUser)
	}

	return response.Success(c, http.StatusOK, apperrors.MsgUserDeleted, nil)
}
