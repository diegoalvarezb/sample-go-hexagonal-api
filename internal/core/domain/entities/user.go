package entities

import (
	"time"

	"github.com/google/uuid"
)

// User representa la entidad de usuario
type User struct {
	ID           uuid.UUID
	Name         string
	Email        string
	PasswordHash string
	Active       bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NewUser crea una nueva instancia de User
func NewUser(name, email, passwordHash string) *User {
	now := time.Now()
	return &User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: passwordHash,
		Name:         name,
		Active:       true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// FullName devuelve el nombre completo del usuario
func (u *User) FullName() string {
	return u.Name
}

// Update actualiza la información del usuario
func (u *User) Update(name, email string) {
	if name != "" {
		u.Name = name
	}
	if email != "" {
		u.Email = email
	}
	u.UpdatedAt = time.Now()
}

// Deactivate desactiva al usuario
func (u *User) Deactivate() {
	u.Active = false
	u.UpdatedAt = time.Now()
}

// Activate activa al usuario
func (u *User) Activate() {
	u.Active = true
	u.UpdatedAt = time.Now()
}
