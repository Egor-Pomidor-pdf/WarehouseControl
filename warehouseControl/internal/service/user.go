package service

import (
	"context"
	"fmt"

	appErrors "github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/errors"
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/models"
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/repository"
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/validator"
	"github.com/google/uuid"
)

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}

func (s *userService) GetUser(ctx context.Context, id uuid.UUID) (*models.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *userService) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *userService) ListUsers(ctx context.Context, limit, offset int) ([]*models.User, error) {
	v := validator.New()
	v.ValidatePagination(limit, offset)
	if !v.IsValid() {
		return nil, fmt.Errorf("%s: %s", appErrors.ErrInvalidItemData, v.ErrorMessage())
	}

	users, err := s.userRepo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	return users, nil
}

