package inbound

import (
	"context"

	"github.com/google/uuid"
	"github.com/user/boilerplate-api-go/internal/core/application/dtos"
)

// UserService define la interfaz para servicios de usuario desde el exterior hacia la aplicación
type UserService interface {
	// CreateUser crea un nuevo usuario
	CreateUser(ctx context.Context, req *dtos.CreateUserRequest) (*dtos.UserResponse, error)

	// GetUserByID recupera un usuario por su ID
	GetUserByID(ctx context.Context, id uuid.UUID) (*dtos.UserResponse, error)

	// UpdateUser actualiza un usuario existente
	UpdateUser(ctx context.Context, id uuid.UUID, req *dtos.UpdateUserRequest) (*dtos.UserResponse, error)

	// DeleteUser elimina un usuario
	DeleteUser(ctx context.Context, id uuid.UUID) error

	// ListUsers recupera todos los usuarios con paginación
	ListUsers(ctx context.Context, limit, offset int) ([]*dtos.UserResponse, error)
}
