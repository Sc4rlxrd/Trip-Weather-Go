package model

import "time"

type User struct {
	ID           int
	Email        string
	PasswordHash string
	Role         Role
	CreationAt   time.Time
}
