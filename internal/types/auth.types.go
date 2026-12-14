package types

type RegisterInput struct {
	email    string
	username string
	password string
}

type LoginInput struct {
	email    string
	password string
}
