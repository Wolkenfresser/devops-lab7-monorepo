package main

import (
	"context"
	"testing"
	"lab7-monorepo/services/user-service/implementation"
	"lab7-monorepo/services/user-service/repository"
	"lab7-monorepo/services/user-service/user"
)

func TestUserService(t *testing.T) {
	repo := repository.NewMemoryRepository()
	svc := implementation.NewService(repo)
	ctx := context.Background()

	id, err := svc.Create(ctx, user.User{Name: "Test", Email: "test@test.com"})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	u, err := svc.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}
	if u.Name != "Test" {
		t.Errorf("Expected Test, got %s", u.Name)
	}
}