package outbound

import (
	"context"

	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/domain/entities"
	"github.com/google/uuid"
)

// UserRepository define la interfaz para operaciones de persistencia de usuarios
type UserRepository interface {
	// Create guarda un nuevo usuario en el repositorio
	Create(ctx context.Context, user *entities.User) error

	// GetByID recupera un usuario por su ID
	GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error)

	// GetByEmail recupera un usuario por su email
	GetByEmail(ctx context.Context, email string) (*entities.User, error)

	// Update actualiza un usuario existente
	Update(ctx context.Context, user *entities.User) error

	// Delete elimina un usuario del repositorio
	Delete(ctx context.Context, id uuid.UUID) error

	// List recupera todos los usuarios con paginación
	List(ctx context.Context, limit, offset int) ([]*entities.User, error)
}
