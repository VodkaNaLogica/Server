package repository

import (
	"Server/internal/model"
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, user model.CreateUserParams) error {

	query := `INSERT INTO users (email, username, password_hash) VALUES ($1, $2, $3)`

	_, err := r.db.ExecContext(
		ctx,
		query,
		user.Email,
		user.Username,
		user.PasswordHash,
	)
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

func (r *Repository) FindByID() {

}

func (r *Repository) FindByEmail(ctx context.Context, email string) (*model.User, error) {

	query := `SELECT id, username, email, password_hash, created_at FROM users WHERE email = $1;`

	user := &model.User{}

	err := r.db.QueryRowContext(
		ctx,
		query,
		email,
	).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.CreateAt,
	)
	if err != nil {
		return nil, ErrUserNotFound
	}

	return user, nil
}

func (r *Repository) FindByUsername(ctx context.Context, username string) (*model.User, error) {

	query := `SELECT id, username, email, password_hash, created_at FROM users WHERE LOWER(username) = LOWER($1);`

	user := &model.User{}

	err := r.db.QueryRowContext(
		ctx,
		query,
		username,
	).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.CreateAt,
	)
	if err != nil {
		return nil, ErrUserNotFound
	}

	return user, nil
}

func (r *Repository) Update() {

}

func (r *Repository) Delete() {

}
