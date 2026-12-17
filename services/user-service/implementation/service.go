package implementation

import (
	"context"
	"github.com/google/uuid"
	"lab7-monorepo/services/user-service/user"
)

type service struct {
	repo user.Repository
}

func NewService(repo user.Repository) user.Service {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, u user.User) (string, error) {
	u.ID = uuid.New().String()
	if err := s.repo.CreateUser(ctx, u); err != nil {
		return "", user.ErrCmdRepo
	}
	return u.ID, nil
}

func (s *service) GetByID(ctx context.Context, id string) (user.User, error) {
	u, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return user.User{}, user.ErrUserNotFound
	}
	return u, nil
}
