package repository

import (
	"auth/model"
	"database/sql"
)

type UserRepository interface {
	Create(username, hashedPassword string) error
	FindByUsername(username string) (*model.User, error)
}

type userRepo struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepo{db: db}
}

func (r *userRepo) Create(username, hashedPassword string) error {
	_, err := r.db.Exec("INSERT INTO info_user (username, password) VALUES ($1, $2)", username, hashedPassword)
	return err
}

func (r *userRepo) FindByUsername(username string) (*model.User, error) {
	row := r.db.QueryRow("SELECT id, username, password, activate, created_at FROM info_user WHERE username=$1", username)
	var u model.User
	err := row.Scan(&u.ID, &u.Username, &u.Password, &u.Activate, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}
