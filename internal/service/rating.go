package service

import (
	"context"
	"errors"
	"time"

	"github.com/MaximShekshaev/kinotowerGOO/internal/dto"
	"github.com/MaximShekshaev/kinotowerGOO/internal/models"
	"github.com/MaximShekshaev/kinotowerGOO/internal/repository"
)

type RatingService interface {
	Create(ctx context.Context, userID, filmID int, req *dto.CreateRatingRequest) (*dto.RatingResponse, error)
	GetByUserID(ctx context.Context, userID int, page, size int) (*dto.RatingListResponse, error)
	Update(ctx context.Context, userID, ratingID int, req *dto.CreateRatingRequest) error
	Delete(ctx context.Context, userID, ratingID int) error
}

type ratingService struct {
	ratingRepo repository.RatingRepository
	filmRepo   repository.FilmRepository
}

func NewRatingService(ratingRepo repository.RatingRepository, filmRepo repository.FilmRepository) RatingService {
	return &ratingService{
		ratingRepo: ratingRepo,
		filmRepo:   filmRepo,
	}
}

func (s *ratingService) Create(ctx context.Context, userID, filmID int, req *dto.CreateRatingRequest) (*dto.RatingResponse, error) {
	// Check if film exists
	_, err := s.filmRepo.GetByID(ctx, filmID)
	if err != nil {
		return nil, err
	}

	// Check if rating already exists
	existingRating, err := s.ratingRepo.GetByFilmAndUser(ctx, filmID, userID)
	if err == nil && existingRating != nil {
		return nil, errors.New("rating already exists for this film")
	}

	rating := &models.Rating{
		FilmID:    filmID,
		UserID:    userID,
		Ball:      req.Ball,
		CreatedAt: time.Now(),
	}

	err = s.ratingRepo.Create(ctx, rating)
	if err != nil {
		return nil, err
	}

	return &dto.RatingResponse{
		ID:     rating.ID,
		FilmID: rating.FilmID,
		Ball:   rating.Ball,
	}, nil
}

func (s *ratingService) GetByUserID(ctx context.Context, userID int, page, size int) (*dto.RatingListResponse, error) {
	offset := (page - 1) * size
	ratings, totalCount, err := s.ratingRepo.GetByUserID(ctx, userID, size, offset)
	if err != nil {
		return nil, err
	}

	ratingResponses := make([]dto.RatingResponse, len(ratings))
	for i, rating := range ratings {
		ratingResponses[i] = dto.RatingResponse{
			ID:     rating.ID,
			FilmID: rating.FilmID,
			Ball:   rating.Ball,
		}
	}

	return &dto.RatingListResponse{
		Ratings:    ratingResponses,
		TotalCount: totalCount,
		Page:       page,
		Size:       size,
	}, nil
}

func (s *ratingService) Update(ctx context.Context, userID, ratingID int, req *dto.CreateRatingRequest) error {
	// Get existing rating
	rating, err := s.ratingRepo.GetByID(ctx, ratingID)
	if err != nil {
		return err
	}

	// Check ownership
	if rating.UserID != userID {
		return errors.New("rating not found or not owned by user")
	}

	// Update
	rating.Ball = req.Ball
	return s.ratingRepo.Update(ctx, rating)
}

func (s *ratingService) Delete(ctx context.Context, userID, ratingID int) error {
	return s.ratingRepo.Delete(ctx, ratingID, userID)
}
