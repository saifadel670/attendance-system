package usecase

import (
	"context"
	"attendance-system/internal/domain"
)

type UserUsecase interface {
	Create(ctx context.Context, user *domain.User) error
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	Delete(ctx context.Context, id int64) error
}

type userUsecase struct {
	userRepo domain.UserRepository
}

func NewUserUsecase(userRepo domain.UserRepository) UserUsecase {
	return &userUsecase{
		userRepo: userRepo,
	}
}

func (u *userUsecase) Create(ctx context.Context, user *domain.User) error {
	return u.userRepo.Create(ctx, user)
}

func (u *userUsecase) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	return u.userRepo.FindByEmail(ctx, email)
}

func (u *userUsecase) Delete(ctx context.Context, id int64) error {
	return u.userRepo.Delete(ctx, id)
}