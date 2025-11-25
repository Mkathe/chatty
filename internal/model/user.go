package model

import "github.com/google/uuid"

type User struct {
	Id             uuid.UUID `json:"id"`
	Username       string    `json:"username"`
	HashedPassword string    `json:"hashedPswd"`
}
