package service

import (
	"context"

	"github.com/MaximShekshaev/kinotowerGOO/internal/dto"
	"github.com/MaximShekshaev/kinotowerGOO/internal/repository"
)

type GenderService interface {
	GetAll(ctx context.Context) ([]*dto.GenderResponse, error)
}

type genderService struct {
	genderRepo repository.GenderRepository
}

func NewGenderService(genderRepo repository.GenderRepository) GenderService {
	return &genderService{genderRepo: genderRepo}
}

func (s *genderService) GetAll(ctx context.Context) ([]*dto.GenderResponse, error) {
	genders, err := s.genderRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	responses := make([]*dto.GenderResponse, len(genders))
	for i, g := range genders {
		responses[i] = &dto.GenderResponse{
			ID:   g.ID,
			Name: g.Name,
		}
	}

	return responses, nil
}
