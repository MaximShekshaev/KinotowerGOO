package repository

import (
	"context"

	"github.com/MaximShekshaev/kinotowerGOO/internal/models"
)

type GenderRepository interface {
	GetAll(ctx context.Context) ([]*models.Gender, error)
}

type genderRepository struct {
	db *DB
}

func NewGenderRepository(db *DB) GenderRepository {
	return &genderRepository{db: db}
}

func (r *genderRepository) GetAll(ctx context.Context) ([]*models.Gender, error) {
	query := `
		SELECT id, name
		FROM genders
		ORDER BY name`

	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var genders []*models.Gender
	for rows.Next() {
		gender := &models.Gender{}
		if err := rows.Scan(&gender.ID, &gender.Name); err != nil {
			return nil, err
		}
		genders = append(genders, gender)
	}

	return genders, nil
}
