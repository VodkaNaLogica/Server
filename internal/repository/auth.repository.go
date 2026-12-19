package repository

import (
	"Server/internal/model"
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

type AuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) Create(ctx context.Context, user model.CreateUserParams) error {

	query := `INSERT INTO users (email, username, password_hash) VALUES ($1, $2, $3)`

	err := r.db.QueryRowContext(
		ctx,
		query,
		user.Email,
		user.Username,
		user.PasswordHash,
	).Scan()
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				switch pgErr.ConstraintName {
				case "users_email_key":
					return ErrEmailAlreadyExists
				case "users_username_unique":
					return ErrUsernameAlreadyExists
				}
			}
		}

		return err
	}
	return nil
}

func (r *AuthRepository) FindByID() {

}

func (r *AuthRepository) FindByEmail(ctx context.Context, email string) error {

	// query := `SELECT id, username, email, password_hash, created_at FROM users WHERE email = $1;`
	return nil
}

func (r *AuthRepository) FindByUsername(ctx context.Context, username string) {

	// query := `SELECT id, username, email, password_hash, created_at FROM users WHERE username = $1;`

}

func (r *AuthRepository) Update() {

}

func (r *AuthRepository) Delete() {

}
