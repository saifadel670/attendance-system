package repository

import (
	"attendance-system/internal/domain"
	"context"
	"database/sql"
	"time"
)

type attendanceRepo struct {
	db *sql.DB
}

func NewAttendanceRepository(db *sql.DB) domain.AttendanceRepository {
	return &attendanceRepo{db: db}
}

func (r *attendanceRepo) Create(ctx context.Context, attendance *domain.Attendance) error {
	query := `
		INSERT INTO attendances(user_id, check_in, created_at, updated_at)
		VALUES($1, $2, $3, $4)
		RETURNING id
	`

	return r.db.QueryRowContext(
		ctx,
		query,
		attendance.UserID,
		attendance.CheckIn,
		time.Now(),
		time.Now(),
	).Scan(&attendance.ID)
}

func (r *attendanceRepo) UpdateCheckOut(ctx context.Context, id int64) error {
	
	query := `
	WITH target AS (
		SELECT id
		FROM attendances
		WHERE user_id = $1
		ORDER BY 
			CASE WHEN check_out IS NULL THEN 0 ELSE 1 END,
			check_in ASC
		LIMIT 1
	)
	UPDATE attendances
	SET check_out = $2,
	    updated_at = $2
	WHERE id IN (SELECT id FROM target)
	RETURNING id;
	`

	_, err := r.db.ExecContext(ctx, query, id, time.Now())
	return err
}

func (r *attendanceRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM attendances WHERE id=$1", id)
	return err
}
