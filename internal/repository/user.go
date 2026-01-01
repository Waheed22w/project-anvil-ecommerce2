package repository

import (
	"database/sql"
	"github.com/Waheed22w/project-anvil-ecommerce/internal/model"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *model.User) (int, error) {
	var id int
	err := r.db.QueryRow(
		"INSERT INTO users (email, name, created_at, updated_at) VALUES ($1, $2, NOW(), NOW()) RETURNING id",
		user.Email, user.Name,
	).Scan(&id)
	return id, err
}

func (r *UserRepository) GetByID(id int) (*model.User, error) {
	var u model.User
	err := r.db.QueryRow(
		"SELECT id, email, name, created_at, updated_at FROM users WHERE id = $1",
		id,
	).Scan(&u.ID, &u.Email, &u.Name, &u.CreatedAt, &u.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &u, err
}
