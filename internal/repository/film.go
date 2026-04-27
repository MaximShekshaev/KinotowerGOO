package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/MaximShekshaev/kinotowerGOO/internal/models"
)

type FilmRepository interface {
	Create(ctx context.Context, film *models.Film) error
	GetByID(ctx context.Context, id int) (*models.Film, error)
	GetAll(ctx context.Context, filters map[string]interface{}, limit, offset int) ([]*models.Film, int, error)
	GetCategories(ctx context.Context) ([]*models.Category, error)
	GetCountries(ctx context.Context) ([]*models.Country, error)
}

type filmRepository struct {
	db *DB
}

func NewFilmRepository(db *DB) FilmRepository {
	return &filmRepository{db: db}
}

func (r *filmRepository) Create(ctx context.Context, film *models.Film) error {
	query := `
		INSERT INTO films (name, country_id, duration, year_of_issue, age, link_img, link_kinopoisk, link_video, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id`

	err := r.db.Pool.QueryRow(ctx, query,
		film.Name, film.CountryID, film.Duration, film.YearOfIssue, film.Age,
		film.LinkImg, film.LinkKinopoisk, film.LinkVideo, film.CreatedAt).Scan(&film.ID)
	return err
}

func (r *filmRepository) GetByID(ctx context.Context, id int) (*models.Film, error) {
	query := `
		SELECT f.id, f.name, f.country_id, f.duration, f.year_of_issue, f.age,
			   f.link_img, f.link_kinopoisk, f.link_video, f.created_at, f.deleted_at,
			   c.id, c.name,
			   AVG(r.ball) as rating_avg,
			   COUNT(rv.id) as review_count
		FROM films f
		LEFT JOIN countries c ON f.country_id = c.id
		LEFT JOIN ratings r ON f.id = r.film_id
		LEFT JOIN reviews rv ON f.id = rv.film_id AND rv.deleted_at IS NULL AND rv.is_approved = true
		WHERE f.id = $1 AND f.deleted_at IS NULL
		GROUP BY f.id, c.id, c.name`

	film := &models.Film{}
	country := &models.Country{}
	var duration, age sql.NullInt32
	var linkImg, linkKinopoisk, deletedAt sql.NullString
	var ratingAvg sql.NullFloat64
	var reviewCount sql.NullInt64

	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&film.ID, &film.Name, &film.CountryID, &duration, &film.YearOfIssue, &age,
		&linkImg, &linkKinopoisk, &film.LinkVideo, &film.CreatedAt, &deletedAt,
		&country.ID, &country.Name, &ratingAvg, &reviewCount)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("film not found")
		}
		return nil, err
	}

	if duration.Valid {
		d := int(duration.Int32)
		film.Duration = &d
	}
	if age.Valid {
		a := int(age.Int32)
		film.Age = &a
	}
	if linkImg.Valid {
		film.LinkImg = &linkImg.String
	}
	if linkKinopoisk.Valid {
		film.LinkKinopoisk = &linkKinopoisk.String
	}
	if deletedAt.Valid {
		t, _ := time.Parse(time.RFC3339, deletedAt.String)
		film.DeletedAt = &t
	}
	if ratingAvg.Valid {
		film.RatingAvg = &ratingAvg.Float64
	}
	if reviewCount.Valid {
		rc := int(reviewCount.Int64)
		film.ReviewCount = &rc
	}

	film.Country = country

	// Get categories
	categories, err := r.getFilmCategories(ctx, film.ID)
	if err != nil {
		return nil, err
	}
	film.Categories = categories

	return film, nil
}

func (r *filmRepository) GetAll(ctx context.Context, filters map[string]interface{}, limit, offset int) ([]*models.Film, int, error) {
	baseQuery := `
		SELECT f.id, f.name, f.country_id, f.duration, f.year_of_issue, f.age,
			   f.link_img, f.link_kinopoisk, f.link_video, f.created_at, f.deleted_at,
			   c.id, c.name,
			   AVG(r.ball) as rating_avg,
			   COUNT(rv.id) as review_count
		FROM films f
		LEFT JOIN countries c ON f.country_id = c.id
		LEFT JOIN ratings r ON f.id = r.film_id
		LEFT JOIN reviews rv ON f.id = rv.film_id AND rv.deleted_at IS NULL AND rv.is_approved = true`

	whereClauses := []string{"f.deleted_at IS NULL"}
	args := []interface{}{}
	argCount := 0

	if categoryID, ok := filters["category_id"]; ok && categoryID != nil {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("EXISTS (SELECT 1 FROM categories_films cf WHERE cf.film_id = f.id AND cf.category_id = $%d)", argCount))
		args = append(args, categoryID)
	}

	if countryID, ok := filters["country_id"]; ok && countryID != nil {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("f.country_id = $%d", argCount))
		args = append(args, countryID)
	}

	if search, ok := filters["search"]; ok && search != nil {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("f.name ILIKE $%d", argCount))
		args = append(args, "%"+search.(string)+"%")
	}

	query := baseQuery + " WHERE " + strings.Join(whereClauses, " AND ") + " GROUP BY f.id, c.id, c.name"

	// Add sorting
	sortBy := "f.name"
	sortOrder := "ASC"
	if sb, ok := filters["sort_by"]; ok && sb != nil {
		switch sb.(string) {
		case "name", "year", "rating":
			sortBy = sb.(string)
		}
	}
	if so, ok := filters["sort_order"]; ok && so != nil {
		if so.(string) == "desc" {
			sortOrder = "DESC"
		}
	}

	switch sortBy {
	case "name":
		query += " ORDER BY f.name " + sortOrder
	case "year":
		query += " ORDER BY f.year_of_issue " + sortOrder
	case "rating":
		query += " ORDER BY AVG(r.ball) " + sortOrder + " NULLS LAST"
	}

	// Get total count
	countQuery := "SELECT COUNT(*) FROM (" + query + ") as subquery"
	var totalCount int
	err := r.db.Pool.QueryRow(ctx, countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	// Add pagination
	query += fmt.Sprintf(" LIMIT %d OFFSET %d", limit, offset)

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var films []*models.Film
	for rows.Next() {
		film := &models.Film{}
		country := &models.Country{}
		var duration, age sql.NullInt32
		var linkImg, linkKinopoisk, deletedAt sql.NullString
		var ratingAvg sql.NullFloat64
		var reviewCount sql.NullInt64

		err := rows.Scan(
			&film.ID, &film.Name, &film.CountryID, &duration, &film.YearOfIssue, &age,
			&linkImg, &linkKinopoisk, &film.LinkVideo, &film.CreatedAt, &deletedAt,
			&country.ID, &country.Name, &ratingAvg, &reviewCount)
		if err != nil {
			return nil, 0, err
		}

		if duration.Valid {
			d := int(duration.Int32)
			film.Duration = &d
		}
		if age.Valid {
			a := int(age.Int32)
			film.Age = &a
		}
		if linkImg.Valid {
			film.LinkImg = &linkImg.String
		}
		if linkKinopoisk.Valid {
			film.LinkKinopoisk = &linkKinopoisk.String
		}
		if deletedAt.Valid {
			t, _ := time.Parse(time.RFC3339, deletedAt.String)
			film.DeletedAt = &t
		}
		if ratingAvg.Valid {
			film.RatingAvg = &ratingAvg.Float64
		}
		if reviewCount.Valid {
			rc := int(reviewCount.Int64)
			film.ReviewCount = &rc
		}

		film.Country = country

		// Get categories for this film
		categories, err := r.getFilmCategories(ctx, film.ID)
		if err != nil {
			return nil, 0, err
		}
		film.Categories = categories

		films = append(films, film)
	}

	return films, totalCount, nil
}

func (r *filmRepository) getFilmCategories(ctx context.Context, filmID int) ([]models.Category, error) {
	query := `
		SELECT c.id, c.name, c.parent_id
		FROM categories c
		JOIN categories_films cf ON c.id = cf.category_id
		WHERE cf.film_id = $1 AND c.deleted_at IS NULL`

	rows, err := r.db.Pool.Query(ctx, query, filmID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var category models.Category
		var parentID sql.NullInt32
		err := rows.Scan(&category.ID, &category.Name, &parentID)
		if err != nil {
			return nil, err
		}
		if parentID.Valid {
			pid := int(parentID.Int32)
			category.ParentID = &pid
		}
		categories = append(categories, category)
	}

	return categories, nil
}

func (r *filmRepository) GetCategories(ctx context.Context) ([]*models.Category, error) {
	query := `
		SELECT id, name, parent_id
		FROM categories
		WHERE deleted_at IS NULL
		ORDER BY name`

	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []*models.Category
	for rows.Next() {
		category := &models.Category{}
		var parentID sql.NullInt32
		err := rows.Scan(&category.ID, &category.Name, &parentID)
		if err != nil {
			return nil, err
		}
		if parentID.Valid {
			pid := int(parentID.Int32)
			category.ParentID = &pid
		}
		categories = append(categories, category)
	}

	return categories, nil
}

func (r *filmRepository) GetCountries(ctx context.Context) ([]*models.Country, error) {
	query := `
		SELECT id, name
		FROM countries
		ORDER BY name`

	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var countries []*models.Country
	for rows.Next() {
		country := &models.Country{}
		err := rows.Scan(&country.ID, &country.Name)
		if err != nil {
			return nil, err
		}
		countries = append(countries, country)
	}

	return countries, nil
}
