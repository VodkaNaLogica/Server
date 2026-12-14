package service

type RegisterInput struct {
	email    string
	username string
	password string
}

type LoginInput struct {
	email    string
	password string
}

func Register(input RegisterInput) error {
	// const cadastradoValidado = authValidator
	return nil
}

func Login(input LoginInput) error {
	return nil
}

// func TokenLogin(input TokenLoginInput) {}
