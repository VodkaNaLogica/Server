package model

import "time"

type RegisterInput struct {
	Email    string
	Username string
	Password string
}

type CreateUserParams struct {
	Email        string
	Username     string
	PasswordHash string
}

type LoginInput struct {
	Identifier string
	Password   string
}

type User struct {
	ID           int64
	Username     string
	Email        string
	PasswordHash string
	CreateAt     time.Time
}
