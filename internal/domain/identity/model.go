package identity

import (
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleOrganizer   Role = "organizer"
	RoleParticipant Role = "participant"
)

func IsValidRole(role Role) bool {
	return role == RoleOrganizer || role == RoleParticipant
}

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	Name         string
	Role         Role
	CreatedAt    time.Time
}
