package service

import (
	"context"

	"github.com/MaximShekshaev/kinotowerGOO/internal/dto"
	"github.com/MaximShekshaev/kinotowerGOO/internal/repository"
)

type UserService interface {
	GetByID(ctx context.Context, id int) (*dto.UserResponse, error)
	Update(ctx context.Context, userID int, req *dto.UpdateUserRequest) error
	Delete(ctx context.Context, userID int) error
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) GetByID(ctx context.Context, id int) (*dto.UserResponse, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &dto.UserResponse{
		ID:        user.ID,
		FIO:       user.FIO,
		Birthday:  user.Birthday,
		GenderID:  user.GenderID,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}, nil
}

func (s *userService) Update(ctx context.Context, userID int, req *dto.UpdateUserRequest) error {
	// Get existing user
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	// Update fields
	user.FIO = req.FIO
	user.Birthday = req.Birthday
	user.GenderID = req.GenderID

	return s.userRepo.Update(ctx, user)
}

func (s *userService) Delete(ctx context.Context, userID int) error {
	return s.userRepo.Delete(ctx, userID)
}
