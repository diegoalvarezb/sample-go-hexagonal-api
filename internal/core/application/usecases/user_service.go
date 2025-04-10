package usecases

import (
	"context"
	"fmt"

	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/application/dtos"
	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/domain/entities"
	repositories "bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/domain/ports"
	"github.com/google/uuid"
)

// UserService implements the user application service
type UserService struct {
	userRepo repositories.UserRepository
}

// NewUserService creates a new user service
func NewUserService(userRepo repositories.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

// CreateUser creates a new user
func (s *UserService) CreateUser(ctx context.Context, req *dtos.CreateUserRequest) (*dtos.UserResponse, error) {
	// Check if user already exists
	existingUser, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err == nil && existingUser != nil {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}

	// Create user entity
	user := entities.NewUser(req.FirstName, req.LastName, req.Email)
	err = s.userRepo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	// Map to response DTO
	return dtos.NewUserResponse(user), nil
}

// GetUserByID retrieves a user by ID
func (s *UserService) GetUserByID(ctx context.Context, id uuid.UUID) (*dtos.UserResponse, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return dtos.NewUserResponse(user), nil
}

// UpdateUser updates an existing user
func (s *UserService) UpdateUser(ctx context.Context, id uuid.UUID, req *dtos.UpdateUserRequest) (*dtos.UserResponse, error) {
	// Get existing user
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Update user fields
	user.Update(req.FirstName, req.LastName)

	// Save changes
	err = s.userRepo.Update(ctx, user)
	if err != nil {
		return nil, err
	}

	return dtos.NewUserResponse(user), nil
}

// DeleteUser deletes a user
func (s *UserService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return s.userRepo.Delete(ctx, id)
}

// ListUsers retrieves all users with pagination
func (s *UserService) ListUsers(ctx context.Context, limit, offset int) ([]*dtos.UserResponse, error) {
	users, err := s.userRepo.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	return dtos.NewUserResponseList(users), nil
}
