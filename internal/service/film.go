package service

import (
	"context"

	"github.com/MaximShekshaev/kinotowerGo/internal/dto"
	"github.com/MaximShekshaev/kinotowerGo/internal/models"
	"github.com/MaximShekshaev/kinotowerGo/internal/repository"
)

type FilmService interface {
	GetAll(ctx context.Context, filters *dto.FilmFilters) (*dto.FilmListResponse, error)
	GetByID(ctx context.Context, id int) (*dto.FilmResponse, error)
	GetCategories(ctx context.Context) ([]*dto.CategoryResponse, error)
	GetCountries(ctx context.Context) ([]*dto.CountryResponse, error)
}

type filmService struct {
	filmRepo repository.FilmRepository
}

func NewFilmService(filmRepo repository.FilmRepository) FilmService {
	return &filmService{filmRepo: filmRepo}
}

func (s *filmService) GetAll(ctx context.Context, filters *dto.FilmFilters) (*dto.FilmListResponse, error) {
	// Prepare filters map
	filterMap := make(map[string]interface{})
	if filters.CategoryID != nil {
		filterMap["category_id"] = *filters.CategoryID
	}
	if filters.CountryID != nil {
		filterMap["country_id"] = *filters.CountryID
	}
	if filters.Search != nil {
		filterMap["search"] = *filters.Search
	}
	if filters.SortBy != nil {
		filterMap["sort_by"] = *filters.SortBy
	}
	if filters.SortOrder != nil {
		filterMap["sort_order"] = *filters.SortOrder
	}

	limit := 10 // default
	if filters.Size > 0 {
		limit = filters.Size
	}
	offset := (filters.Page - 1) * limit

	films, totalCount, err := s.filmRepo.GetAll(ctx, filterMap, limit, offset)
	if err != nil {
		return nil, err
	}

	filmResponses := make([]dto.FilmResponse, len(films))
	for i, film := range films {
		filmResponses[i] = s.convertFilmToDTO(film)
	}

	return &dto.FilmListResponse{
		Films:      filmResponses,
		TotalCount: totalCount,
		Page:       filters.Page,
		Size:       limit,
	}, nil
}

func (s *filmService) GetByID(ctx context.Context, id int) (*dto.FilmResponse, error) {
	film, err := s.filmRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	response := s.convertFilmToDTO(film)
	return &response, nil
}

func (s *filmService) GetCategories(ctx context.Context) ([]*dto.CategoryResponse, error) {
	categories, err := s.filmRepo.GetCategories(ctx)
	if err != nil {
		return nil, err
	}

	categoryResponses := make([]*dto.CategoryResponse, len(categories))
	for i, category := range categories {
		categoryResponses[i] = &dto.CategoryResponse{
			ID:       category.ID,
			Name:     category.Name,
			ParentID: category.ParentID,
		}
	}

	return categoryResponses, nil
}

func (s *filmService) GetCountries(ctx context.Context) ([]*dto.CountryResponse, error) {
	countries, err := s.filmRepo.GetCountries(ctx)
	if err != nil {
		return nil, err
	}

	countryResponses := make([]*dto.CountryResponse, len(countries))
	for i, country := range countries {
		countryResponses[i] = &dto.CountryResponse{
			ID:   country.ID,
			Name: country.Name,
		}
	}

	return countryResponses, nil
}

func (s *filmService) convertFilmToDTO(film *models.Film) dto.FilmResponse {
	response := dto.FilmResponse{
		ID:            film.ID,
		Name:          film.Name,
		Duration:      film.Duration,
		YearOfIssue:   film.YearOfIssue,
		Age:           film.Age,
		LinkImg:       film.LinkImg,
		LinkKinopoisk: film.LinkKinopoisk,
		LinkVideo:     film.LinkVideo,
		RatingAvg:     film.RatingAvg,
		ReviewCount:   film.ReviewCount,
		CreatedAt:     film.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if film.Country != nil {
		response.Country = &dto.CountryResponse{
			ID:   film.Country.ID,
			Name: film.Country.Name,
		}
	}

	if len(film.Categories) > 0 {
		categories := make([]dto.CategoryResponse, len(film.Categories))
		for i, cat := range film.Categories {
			categories[i] = dto.CategoryResponse{
				ID:       cat.ID,
				Name:     cat.Name,
				ParentID: cat.ParentID,
			}
		}
		response.Categories = categories
	}

	return response
}
