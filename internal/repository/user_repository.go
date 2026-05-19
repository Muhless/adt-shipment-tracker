package repository

import (
	"adt-shipment-tracker/internal/domain"
	"database/sql"
	"time"
)

type UserRepository interface {
	Create(user *domain.User) error
	FindByEmail(email string) (*domain.User, error)
	FindByID(id int) (*domain.User, error)
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db}
}

func (r *userRepository) Create(user *domain.User) error {
	query := `INSERT INTO users (name,email, password, role, created_at) VALUES ($1,$2,$3,$4,$5) RETURNING id`
	return r.db.QueryRow(query, user.Name, user.Email, user.Password, user.Role, time.Now()).Scan(&user.ID)
}

func (r *userRepository) FindByEmail(email string) (*domain.User, error) {
	query := `SELECT id,name,email,role,created_at 
	FROM users
	WHERE email = $1 AND deleted_at IS NULL`

	user := &domain.User{}

	err := r.db.QueryRow(query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *userRepository) FindByID(id int) (*domain.User, error) {
	query := `SELECT id,name,email,password,role,created_at
	FROM users
	WHERE id = $1 AND deleted_at IS NULL`

	users := &domain.User{}

	err := r.db.QueryRow(query, id).Scan(
		&users.ID,
		&users.Name,
		&users.Name,
		&users.Password,
		&users.Role,
		&users.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return users, nil
}
