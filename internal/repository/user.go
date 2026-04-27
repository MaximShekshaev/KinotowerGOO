package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/MaximShekshaev/kinotowerGOO/internal/models"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id int) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, id int) error
}

type userRepository struct {
	db *DB
}

func NewUserRepository(db *DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (fio, birthday, gender_id, email, password, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`

	err := r.db.Pool.QueryRow(ctx, query,
		user.FIO, user.Birthday, user.GenderID, user.Email, user.Password, user.CreatedAt).Scan(&user.ID)
	if err != nil {
		return err
	}

	return nil
}

func (r *userRepository) GetByID(ctx context.Context, id int) (*models.User, error) {
	query := `
		SELECT id, fio, birthday, gender_id, email, password, created_at, deleted_at
		FROM users
		WHERE id = $1 AND deleted_at IS NULL`

	user := &models.User{}
	var birthday sql.NullString
	var deletedAt sql.NullTime

	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.FIO, &birthday, &user.GenderID, &user.Email,
		&user.Password, &user.CreatedAt, &deletedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	if birthday.Valid {
		user.Birthday = &birthday.String
	}
	if deletedAt.Valid {
		user.DeletedAt = &deletedAt.Time
	}

	return user, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `
		SELECT id, fio, birthday, gender_id, email, password, created_at, deleted_at
		FROM users
		WHERE email = $1 AND deleted_at IS NULL`

	user := &models.User{}
	var birthday sql.NullString
	var deletedAt sql.NullTime

	err := r.db.Pool.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.FIO, &birthday, &user.GenderID, &user.Email,
		&user.Password, &user.CreatedAt, &deletedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	if birthday.Valid {
		user.Birthday = &birthday.String
	}
	if deletedAt.Valid {
		user.DeletedAt = &deletedAt.Time
	}

	return user, nil
}

func (r *userRepository) Update(ctx context.Context, user *models.User) error {
	query := `
		UPDATE users
		SET fio = $1, birthday = $2, gender_id = $3
		WHERE id = $4 AND deleted_at IS NULL`

	_, err := r.db.Pool.Exec(ctx, query, user.FIO, user.Birthday, user.GenderID, user.ID)
	return err
}

func (r *userRepository) Delete(ctx context.Context, id int) error {
	query := `
		UPDATE users
		SET deleted_at = $1
		WHERE id = $2 AND deleted_at IS NULL`

	_, err := r.db.Pool.Exec(ctx, query, time.Now(), id)
	return err
}
