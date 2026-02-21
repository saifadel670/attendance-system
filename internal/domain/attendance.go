package domain

import (
	"context"
	"time"
)

type Attendance struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	CheckIn   time.Time  `json:"check_in"`
	CheckOut  *time.Time `json:"check_out,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}


type AttendanceRepository interface {
	Create(ctx context.Context, attendance *Attendance) error
	UpdateCheckOut(ctx context.Context, id int64) error
	Delete(ctx context.Context, id int64) error
}