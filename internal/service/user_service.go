package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"go-rest-api/internal/domain"
	"go-rest-api/internal/store"
	"go-rest-api/pkg/password"
)

type userService struct {
	userStore store.UserStore
}

// NewUserService creates a new user service
func NewUserService(userStore store.UserStore) UserService {
	return &userService{
		userStore: userStore,
	}
}

func (s *userService) CreateUser(ctx context.Context, req domain.CreateUserRequest) (*domain.User, error) {
	// Check if user already exists
	existing, err := s.userStore.GetByEmail(ctx, req.Email)
	if err != nil && err != store.ErrNotFound {
		return nil, fmt.Errorf("failed to check existing user: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}

	// Hash password
	hashedPassword, err := password.Hash(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user entity
	user := &domain.User{
		ID:             uuid.New(),
		Email:          req.Email,
		Name:           req.Name,
		HashedPassword: hashedPassword,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// Save to database
	if err := s.userStore.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (s *userService) GetUser(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	user, err := s.userStore.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *userService) UpdateUser(ctx context.Context, id uuid.UUID, req domain.UpdateUserRequest) (*domain.User, error) {
	// Get existing user
	user, err := s.userStore.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if req.Email != "" {
		// Check if email is already taken by another user
		existing, err := s.userStore.GetByEmail(ctx, req.Email)
		if err != nil && err != store.ErrNotFound {
			return nil, fmt.Errorf("failed to check existing email: %w", err)
		}
		if existing != nil && existing.ID != id {
			return nil, fmt.Errorf("email already in use")
		}
		user.Email = req.Email
	}
	if req.Name != "" {
		user.Name = req.Name
	}

	// Save changes
	if err := s.userStore.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *userService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return s.userStore.Delete(ctx, id)
}

func (s *userService) ListUsers(ctx context.Context, limit, offset int) ([]*domain.User, error) {
	// Set default and max limits
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	return s.userStore.List(ctx, limit, offset)
}
