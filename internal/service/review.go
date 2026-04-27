package service

import (
	"context"
	"time"

	"github.com/MaximShekshaev/kinotowerGOO/internal/dto"
	"github.com/MaximShekshaev/kinotowerGOO/internal/models"
	"github.com/MaximShekshaev/kinotowerGOO/internal/repository"
)

type ReviewService interface {
	Create(ctx context.Context, userID, filmID int, req *dto.CreateReviewRequest) (*dto.ReviewResponse, error)
	GetByFilmID(ctx context.Context, filmID int, page, size int) (*dto.ReviewListResponse, error)
	GetByUserID(ctx context.Context, userID int, page, size int) (*dto.ReviewListResponse, error)
	Delete(ctx context.Context, reviewID, userID int) error
}

type reviewService struct {
	reviewRepo repository.ReviewRepository
	filmRepo   repository.FilmRepository
}

func NewReviewService(reviewRepo repository.ReviewRepository, filmRepo repository.FilmRepository) ReviewService {
	return &reviewService{
		reviewRepo: reviewRepo,
		filmRepo:   filmRepo,
	}
}

func (s *reviewService) Create(ctx context.Context, userID, filmID int, req *dto.CreateReviewRequest) (*dto.ReviewResponse, error) {
	// Check if film exists
	_, err := s.filmRepo.GetByID(ctx, filmID)
	if err != nil {
		return nil, err
	}

	review := &models.Review{
		FilmID:     filmID,
		UserID:     userID,
		Message:    req.Message,
		CreatedAt:  time.Now(),
		IsApproved: false, // Reviews need approval
	}

	err = s.reviewRepo.Create(ctx, review)
	if err != nil {
		return nil, err
	}

	return &dto.ReviewResponse{
		ID:         review.ID,
		FilmID:     review.FilmID,
		Message:    review.Message,
		CreatedAt:  review.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		IsApproved: review.IsApproved,
	}, nil
}

func (s *reviewService) GetByFilmID(ctx context.Context, filmID int, page, size int) (*dto.ReviewListResponse, error) {
	offset := (page - 1) * size
	reviews, totalCount, err := s.reviewRepo.GetByFilmID(ctx, filmID, size, offset)
	if err != nil {
		return nil, err
	}

	reviewResponses := make([]dto.ReviewResponse, len(reviews))
	for i, review := range reviews {
		reviewResponses[i] = dto.ReviewResponse{
			ID:         review.ID,
			FilmID:     review.FilmID,
			Message:    review.Message,
			CreatedAt:  review.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			IsApproved: review.IsApproved,
		}

		if review.User != nil {
			reviewResponses[i].User = &dto.UserResponse{
				ID:    review.User.ID,
				FIO:   review.User.FIO,
				Email: review.User.Email,
			}
		}
	}

	return &dto.ReviewListResponse{
		Reviews:    reviewResponses,
		TotalCount: totalCount,
		Page:       page,
		Size:       size,
	}, nil
}

func (s *reviewService) GetByUserID(ctx context.Context, userID int, page, size int) (*dto.ReviewListResponse, error) {
	offset := (page - 1) * size
	reviews, totalCount, err := s.reviewRepo.GetByUserID(ctx, userID, size, offset)
	if err != nil {
		return nil, err
	}

	reviewResponses := make([]dto.ReviewResponse, len(reviews))
	for i, review := range reviews {
		reviewResponses[i] = dto.ReviewResponse{
			ID:         review.ID,
			FilmID:     review.FilmID,
			Message:    review.Message,
			CreatedAt:  review.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			IsApproved: review.IsApproved,
		}
	}

	return &dto.ReviewListResponse{
		Reviews:    reviewResponses,
		TotalCount: totalCount,
		Page:       page,
		Size:       size,
	}, nil
}

func (s *reviewService) Delete(ctx context.Context, reviewID, userID int) error {
	return s.reviewRepo.Delete(ctx, reviewID, userID)
}
