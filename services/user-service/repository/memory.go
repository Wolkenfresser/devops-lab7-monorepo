package repository

import (
	"context"
	"sync"
	"lab7-monorepo/services/user-service/user"
)

type memoryRepo struct {
	mu    sync.RWMutex
	users map[string]user.User
}

func NewMemoryRepository() user.Repository {
	return &memoryRepo{users: make(map[string]user.User)}
}

func (r *memoryRepo) CreateUser(ctx context.Context, u user.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.users[u.ID] = u
	return nil
}

func (r *memoryRepo) GetUserByID(ctx context.Context, id string) (user.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.users[id]
	if !ok {
		return user.User{}, user.ErrUserNotFound
	}
	return u, nil
}