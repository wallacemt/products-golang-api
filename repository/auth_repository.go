package repository

import (
	"database/sql"
	"go-api/model"
)

type AuthRepository struct {
	connection *sql.DB
}

func NewAuthRepository(connection *sql.DB) *AuthRepository {
	return &AuthRepository{connection: connection}
}

func (r *AuthRepository) CreateUser(user *model.User) error {
	query := `
		INSERT INTO users (id, name, email, password)
		VALUES ($1, $2, $3, $4)
	`
	_, err := r.connection.Exec(
		query,
		user.ID,
		user.Name,
		user.Email,
		user.Password,
	)

	return err
}

func (r *AuthRepository) FindByEmail(email string)( *model.User, error) {
	query := `
		SELECT id, name, email, password
		FROM users
		WHERE email = $1
	`

	var user model.User

	err := r.connection.QueryRow(query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Password,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
