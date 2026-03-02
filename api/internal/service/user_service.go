package service

import (
	"context"
	"encoding/json"
	"errors"

	"api/internal/domain"
)

var ErrUserNotFound = errors.New("usuário não possui segmentações")

type UserRepository interface {
	GetUserSegmentations(ctx context.Context, userID int) ([]domain.SegmentationRow, error)
}

type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetUserSegmentations(ctx context.Context, userID int) (*domain.UserSegmentationsResponse, error) {
	rows, err := s.repo.GetUserSegmentations(ctx, userID)
	if err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		return nil, ErrUserNotFound
	}

	response := &domain.UserSegmentationsResponse{
		UserID:        userID,
		Segmentations: make(map[string][]domain.SegmentationItem),
	}

	for _, row := range rows {
		groupKey := pluralize(row.Type)

		item := domain.SegmentationItem{
			Name: row.Name,
			Data: json.RawMessage(row.Data),
		}

		response.Segmentations[groupKey] = append(response.Segmentations[groupKey], item)
	}

	return response, nil
}

func pluralize(singular string) string {
	switch singular {
	case "specialty":
		return "specialties"
	case "drug":
		return "drugs"
	case "patient":
		return "patients"
	default:
		return singular + "s"
	}
}
