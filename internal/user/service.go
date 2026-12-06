package user

import (
	"context"
	"fmt"
	"strings"
	"uuid"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Get(ctx context.Context, id string) (User, error) {
	return s.repo.ByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, payload CreateUserRequest) (User, error) {

	if strings.TrimSpace(payload.Name) == "" {
		return User{}, ErrNameRequired
	}
	// add new user
	newID := uuid.New().String()
	newUser := User{
		ID:   newID,
		Name: payload.Name,
	}

	if err := s.repo.Create(ctx, newUser); err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}
	return newUser, nil
}

func (s *Service) List(ctx context.Context) ([]User, error) {
	return s.repo.List(ctx)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *Service) Update(ctx context.Context, id string, payload UpdateUserRequest) (User, error) {
	if strings.TrimSpace(payload.Name) == "" {
		return User{}, ErrNameRequired
	}

	updatedUser, err := s.repo.Update(ctx, id, payload)
	if err != nil {
		return User{}, fmt.Errorf("update user: %w", err)
	}

	return updatedUser, nil
}
