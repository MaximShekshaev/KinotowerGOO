package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/MaximShekshaev/kinotowerGOO/internal/models"
)

type RatingRepository interface {
	Create(ctx context.Context, rating *models.Rating) error
	GetByID(ctx context.Context, id int) (*models.Rating, error)
	GetByUserID(ctx context.Context, userID int, limit, offset int) ([]*models.Rating, int, error)
	GetByFilmAndUser(ctx context.Context, filmID, userID int) (*models.Rating, error)
	Update(ctx context.Context, rating *models.Rating) error
	Delete(ctx context.Context, id, userID int) error
}

type ratingRepository struct {
	db *DB
}

func NewRatingRepository(db *DB) RatingRepository {
	return &ratingRepository{db: db}
}

func (r *ratingRepository) Create(ctx context.Context, rating *models.Rating) error {
	query := `
		INSERT INTO ratings (film_id, user_id, ball, created_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id`

	err := r.db.Pool.QueryRow(ctx, query,
		rating.FilmID, rating.UserID, rating.Ball, rating.CreatedAt).Scan(&rating.ID)
	return err
}

func (r *ratingRepository) GetByID(ctx context.Context, id int) (*models.Rating, error) {
	query := `
		SELECT id, film_id, user_id, ball, created_at
		FROM ratings
		WHERE id = $1`

	rating := &models.Rating{}
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&rating.ID, &rating.FilmID, &rating.UserID, &rating.Ball, &rating.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("rating not found")
		}
		return nil, err
	}

	return rating, nil
}

func (r *ratingRepository) GetByUserID(ctx context.Context, userID int, limit, offset int) ([]*models.Rating, int, error) {
	// Get total count
	countQuery := `SELECT COUNT(*) FROM ratings WHERE user_id = $1`

	var totalCount int
	err := r.db.Pool.QueryRow(ctx, countQuery, userID).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT r.id, r.film_id, r.user_id, r.ball, r.created_at,
			   f.id, f.name
		FROM ratings r
		JOIN films f ON r.film_id = f.id
		WHERE r.user_id = $1
		ORDER BY r.created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.db.Pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var ratings []*models.Rating
	for rows.Next() {
		rating := &models.Rating{}
		film := &models.Film{}

		err := rows.Scan(
			&rating.ID, &rating.FilmID, &rating.UserID, &rating.Ball, &rating.CreatedAt,
			&film.ID, &film.Name)
		if err != nil {
			return nil, 0, err
		}

		rating.Film = film
		ratings = append(ratings, rating)
	}

	return ratings, totalCount, nil
}

func (r *ratingRepository) GetByFilmAndUser(ctx context.Context, filmID, userID int) (*models.Rating, error) {
	query := `
		SELECT id, film_id, user_id, ball, created_at
		FROM ratings
		WHERE film_id = $1 AND user_id = $2`

	rating := &models.Rating{}
	err := r.db.Pool.QueryRow(ctx, query, filmID, userID).Scan(
		&rating.ID, &rating.FilmID, &rating.UserID, &rating.Ball, &rating.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("rating not found")
		}
		return nil, err
	}

	return rating, nil
}

func (r *ratingRepository) Update(ctx context.Context, rating *models.Rating) error {
	query := `
		UPDATE ratings
		SET ball = $1
		WHERE id = $2 AND user_id = $3`

	result, err := r.db.Pool.Exec(ctx, query, rating.Ball, rating.ID, rating.UserID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.New("rating not found or not owned by user")
	}

	return nil
}

func (r *ratingRepository) Delete(ctx context.Context, id, userID int) error {
	query := `DELETE FROM ratings WHERE id = $1 AND user_id = $2`

	result, err := r.db.Pool.Exec(ctx, query, id, userID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.New("rating not found or not owned by user")
	}

	return nil
}
