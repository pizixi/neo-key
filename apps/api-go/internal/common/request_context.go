package common

import "github.com/google/uuid"

type UserInfo struct {
	UserID   uuid.UUID
	Username string
	Role     string
}

