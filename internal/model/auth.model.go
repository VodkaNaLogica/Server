package model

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
	Email    string
	Password string
}
