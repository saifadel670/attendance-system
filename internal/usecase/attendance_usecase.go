package usecase

import (
	"context"
	"attendance-system/internal/domain"
)

type AttendanceUsecase interface {
	Create(ctx context.Context, attendance *domain.Attendance) error
	CheckOut(ctx context.Context, attendanceID int64) error
	Delete(ctx context.Context, id int64) error
}

type attendanceUsecase struct {
	repo domain.AttendanceRepository
}

func NewAttendanceUsecase(repo domain.AttendanceRepository) AttendanceUsecase {
	return &attendanceUsecase{repo: repo}
}

func (u *attendanceUsecase) Create(ctx context.Context, attendance *domain.Attendance) error {
	return u.repo.Create(ctx, attendance)
}

func (u *attendanceUsecase) CheckOut(ctx context.Context, attendanceID int64) error {
	return u.repo.UpdateCheckOut(ctx, attendanceID)
}

func (u *attendanceUsecase) Delete(ctx context.Context, id int64) error {
	return u.repo.Delete(ctx, id)
}