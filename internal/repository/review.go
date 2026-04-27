package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/MaximShekshaev/kinotowerGOO/internal/models"
)

type ReviewRepository interface {
	Create(ctx context.Context, review *models.Review) error
	GetByID(ctx context.Context, id int) (*models.Review, error)
	GetByFilmID(ctx context.Context, filmID int, limit, offset int) ([]*models.Review, int, error)
	GetByUserID(ctx context.Context, userID int, limit, offset int) ([]*models.Review, int, error)
	Delete(ctx context.Context, id, userID int) error
}

type reviewRepository struct {
	db *DB
}

func NewReviewRepository(db *DB) ReviewRepository {
	return &reviewRepository{db: db}
}

func (r *reviewRepository) Create(ctx context.Context, review *models.Review) error {
	query := `
		INSERT INTO reviews (film_id, user_id, message, created_at, is_approved)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	err := r.db.Pool.QueryRow(ctx, query,
		review.FilmID, review.UserID, review.Message, review.CreatedAt, review.IsApproved).Scan(&review.ID)
	return err
}

func (r *reviewRepository) GetByID(ctx context.Context, id int) (*models.Review, error) {
	query := `
		SELECT id, film_id, user_id, message, created_at, is_approved, deleted_at
		FROM reviews
		WHERE id = $1 AND deleted_at IS NULL`

	review := &models.Review{}
	var deletedAt sql.NullTime

	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&review.ID, &review.FilmID, &review.UserID, &review.Message,
		&review.CreatedAt, &review.IsApproved, &deletedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("review not found")
		}
		return nil, err
	}

	if deletedAt.Valid {
		review.DeletedAt = &deletedAt.Time
	}

	return review, nil
}

func (r *reviewRepository) GetByFilmID(ctx context.Context, filmID int, limit, offset int) ([]*models.Review, int, error) {
	// Get total count
	countQuery := `
		SELECT COUNT(*)
		FROM reviews
		WHERE film_id = $1 AND deleted_at IS NULL AND is_approved = true`

	var totalCount int
	err := r.db.Pool.QueryRow(ctx, countQuery, filmID).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT r.id, r.film_id, r.user_id, r.message, r.created_at, r.is_approved, r.deleted_at,
			   u.id, u.fio, u.email
		FROM reviews r
		JOIN users u ON r.user_id = u.id
		WHERE r.film_id = $1 AND r.deleted_at IS NULL AND r.is_approved = true
		ORDER BY r.created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.db.Pool.Query(ctx, query, filmID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var reviews []*models.Review
	for rows.Next() {
		review := &models.Review{}
		user := &models.User{}
		var deletedAt sql.NullTime

		err := rows.Scan(
			&review.ID, &review.FilmID, &review.UserID, &review.Message,
			&review.CreatedAt, &review.IsApproved, &deletedAt,
			&user.ID, &user.FIO, &user.Email)
		if err != nil {
			return nil, 0, err
		}

		if deletedAt.Valid {
			review.DeletedAt = &deletedAt.Time
		}

		review.User = user
		reviews = append(reviews, review)
	}

	return reviews, totalCount, nil
}

func (r *reviewRepository) GetByUserID(ctx context.Context, userID int, limit, offset int) ([]*models.Review, int, error) {
	// Get total count
	countQuery := `
		SELECT COUNT(*)
		FROM reviews
		WHERE user_id = $1 AND deleted_at IS NULL`

	var totalCount int
	err := r.db.Pool.QueryRow(ctx, countQuery, userID).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT r.id, r.film_id, r.user_id, r.message, r.created_at, r.is_approved, r.deleted_at,
			   f.id, f.name
		FROM reviews r
		JOIN films f ON r.film_id = f.id
		WHERE r.user_id = $1 AND r.deleted_at IS NULL
		ORDER BY r.created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.db.Pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var reviews []*models.Review
	for rows.Next() {
		review := &models.Review{}
		film := &models.Film{}
		var deletedAt sql.NullTime

		err := rows.Scan(
			&review.ID, &review.FilmID, &review.UserID, &review.Message,
			&review.CreatedAt, &review.IsApproved, &deletedAt,
			&film.ID, &film.Name)
		if err != nil {
			return nil, 0, err
		}

		if deletedAt.Valid {
			review.DeletedAt = &deletedAt.Time
		}

		review.Film = film
		reviews = append(reviews, review)
	}

	return reviews, totalCount, nil
}

func (r *reviewRepository) Delete(ctx context.Context, id, userID int) error {
	query := `
		UPDATE reviews
		SET deleted_at = $1
		WHERE id = $2 AND user_id = $3 AND deleted_at IS NULL`

	result, err := r.db.Pool.Exec(ctx, query, time.Now(), id, userID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.New("review not found or not owned by user")
	}

	return nil
}
