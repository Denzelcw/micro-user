package service

import (
	"account/internal/model"
	"context"
	"time"

	"github.com/rs/zerolog"
)

type AccountService struct {
	repo Repository
	log  *zerolog.Logger
}

func New(repo Repository, log *zerolog.Logger) *AccountService {
	return &AccountService{repo: repo, log: log}
}

type Repository interface {
	CreateUser(context.Context, model.User) error
	GetUser(context.Context, uint64) (model.User, error)
	GetUsers(context.Context, int, int) ([]model.User, error)
	DeleteUser(context.Context, uint64) error
	UpdateUser(context.Context, uint64, model.UpdateUser) error
}

func (s *AccountService) CreateUser(ctx context.Context, newUser model.CreateUser) error {
	user := model.User{
		Login:      newUser.Login,
		Email:      newUser.Email,
		Phone:      newUser.Phone,
		FirstName:  newUser.FirstName,
		LastName:   newUser.LastName,
		MiddleName: newUser.MiddleName,
		Age:        newUser.Age,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	return s.repo.CreateUser(ctx, user)
}

func (s *AccountService) GetUser(ctx context.Context, userId uint64) (model.User, error) {
	return s.repo.GetUser(ctx, userId)
}

func (s *AccountService) GetUsers(ctx context.Context, limit, offset int) ([]model.User, error) {
	return s.repo.GetUsers(ctx, limit, offset)
}

func (s *AccountService) DeleteUser(ctx context.Context, userId uint64) error {
	return s.repo.DeleteUser(ctx, userId)
}

func (s *AccountService) UpdateUser(ctx context.Context, userId uint64, update model.UpdateUser) error {
	return s.repo.UpdateUser(ctx, userId, update)
}
