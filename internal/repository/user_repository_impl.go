package repository


import (
	"context"
	"database/sql"
	"attendance-system/internal/domain"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) domain.UserRepository {
	return &userRepository{db}
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	query := `INSERT INTO users(name, email, password) 
	          VALUES($1,$2,$3) RETURNING id`

	return r.db.QueryRowContext(ctx, query,
		user.Name,
		user.Email,
		user.Password,
	).Scan(&user.ID)
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `SELECT id,name,email,password FROM users WHERE email=$1`

	row := r.db.QueryRowContext(ctx, query, email)

	user := new(domain.User)
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *userRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM users WHERE id=$1", id)
	return err
}