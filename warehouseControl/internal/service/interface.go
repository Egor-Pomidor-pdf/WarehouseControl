package service

import (
	"context"

	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/dto"
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/models"
	"github.com/google/uuid"
)

type ItemService interface {
	CreateItem(ctx context.Context, userID uuid.UUID, req *dto.CreateItemRequest) (*models.Item, error)
	GetItem(ctx context.Context, id uuid.UUID) (*models.Item, error)
	ListItems(ctx context.Context, limit, offset int) ([]*models.Item, error)
	UpdateItem(ctx context.Context, userID uuid.UUID, id uuid.UUID, req *dto.UpdateItemRequest) (*models.Item, error)
	DeleteItem(ctx context.Context, userID uuid.UUID, id uuid.UUID) error

	GetItemHistory(ctx context.Context, itemID uuid.UUID, filter *models.HistoryFilter, limit, offset int) ([]*models.ItemHistory, error)
}

type UserService interface {
	GetUser(ctx context.Context, id uuid.UUID) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	ListUsers(ctx context.Context, limit, offset int) ([]*models.User, error)

}
