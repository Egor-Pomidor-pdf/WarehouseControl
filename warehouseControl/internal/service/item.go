package service

import (
	"context"
	"fmt"
	"time"

	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/dto"
	appErrors "github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/errors"
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/models"
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/repository"
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/validator"
	"github.com/google/uuid"
	"github.com/wb-go/wbf/zlog"
)

type itemService struct {
	itemRepo repository.ItemRepository
}

func NewItemService(itemRepo repository.ItemRepository) ItemService {
	return &itemService{
		itemRepo: itemRepo,
	}
}


func (s *itemService) CreateItem(ctx context.Context, userID uuid.UUID, req *dto.CreateItemRequest) (*models.Item, error) {
	v := validator.New()
	v.ValidateCreateItemRequest(req)
	if !v.IsValid() {
		zlog.Logger.Warn().Str("errors", v.ErrorMessage()).Msg("ItemService: invalid create item request")
		return nil, fmt.Errorf("%s: %s", appErrors.ErrInvalidItemData, v.ErrorMessage())
	}

	now := time.Now()
	item := &models.Item{
		ID:        uuid.New(),
		Name:      req.Name,
		SKU:       req.SKU,
		Quantity:  req.Quantity,
		Location:  req.Location,
		CreatedAt: now,
		UpdatedAt: now,
		CreatedBy: userID,
		UpdatedBy: userID,
	}

	created, err := s.itemRepo.Create(ctx, item)
	if err != nil {
		zlog.Logger.Error().Err(err).Str("user_id", userID.String()).Msg("ItemService: failed to create item in repository")
		return nil, err
	}

	zlog.Logger.Info().
		Str("item_id", created.ID.String()).
		Str("sku", created.SKU).
		Str("user_id", userID.String()).
		Msg("ItemService: item created successfully")
	return created, nil
}

func (s *itemService) GetItem(ctx context.Context, id uuid.UUID) (*models.Item, error) {
	item, err := s.itemRepo.GetByID(ctx, id)
	if err != nil {
		zlog.Logger.Warn().Str("id", id.String()).Msg("ItemService: item not found")
		return nil, err
	}
	return item, nil
}

func (s *itemService) ListItems(ctx context.Context, limit, offset int) ([]*models.Item, error) {
	v := validator.New()
	v.ValidatePagination(limit, offset)
	if !v.IsValid() {
		zlog.Logger.Warn().Str("errors", v.ErrorMessage()).Msg("ItemService: invalid pagination params")
		return nil, fmt.Errorf("%s: %s", appErrors.ErrInvalidItemData, v.ErrorMessage())
	}

	items, err := s.itemRepo.GetAll(ctx, limit, offset)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("ItemService: failed to list items")
		return nil, err
	}

	zlog.Logger.Debug().
		Int("count", len(items)).
		Int("limit", limit).
		Int("offset", offset).
		Msg("ItemService: items listed")
	return items, nil
}

func (s *itemService) UpdateItem(ctx context.Context, userID uuid.UUID, id uuid.UUID, req *dto.UpdateItemRequest) (*models.Item, error) {
	v := validator.New()
	v.ValidateUpdateItemRequest(req)
	if !v.IsValid() {
		zlog.Logger.Warn().Str("errors", v.ErrorMessage()).Msg("ItemService: invalid update item request")
		return nil, fmt.Errorf("%s: %s", appErrors.ErrInvalidItemData, v.ErrorMessage())
	}

	current, err := s.itemRepo.GetByID(ctx, id)
	if err != nil {
		zlog.Logger.Warn().Str("id", id.String()).Msg("ItemService: item not found for update")
		return nil, err
	}

	if req.Name != nil {
		current.Name = *req.Name
	}
	if req.SKU != nil {
		current.SKU = *req.SKU
	}
	if req.Quantity != nil {
		current.Quantity = *req.Quantity
	}
	if req.Location != nil {
		current.Location = *req.Location
	}

	current.UpdatedAt = time.Now()
	current.UpdatedBy = userID

	updated, err := s.itemRepo.Update(ctx, current)
	if err != nil {
		zlog.Logger.Error().
			Err(err).
			Str("item_id", id.String()).
			Str("user_id", userID.String()).
			Msg("ItemService: failed to update item in repository")
		return nil, err
	}

	zlog.Logger.Info().
		Str("item_id", updated.ID.String()).
		Str("updated_by", userID.String()).
		Msg("ItemService: item updated successfully")
	return updated, nil
}

func (s *itemService) DeleteItem(ctx context.Context, userID uuid.UUID, id uuid.UUID) error {
	_, err := s.itemRepo.GetByID(ctx, id)
	if err != nil {
		zlog.Logger.Warn().Str("id", id.String()).Msg("ItemService: item not found for deletion")
		return err
	}

	if err := s.itemRepo.Delete(ctx, id); err != nil {
		zlog.Logger.Error().
			Err(err).
			Str("item_id", id.String()).
			Str("user_id", userID.String()).
			Msg("ItemService: failed to delete item")
		return err
	}

	zlog.Logger.Info().
		Str("item_id", id.String()).
		Str("deleted_by", userID.String()).
		Msg("ItemService: item deleted successfully")
	return nil
}

func (s *itemService) GetItemHistory(ctx context.Context, itemID uuid.UUID, filter *models.HistoryFilter, limit, offset int) ([]*models.ItemHistory, error) {
	v := validator.New()
	v.ValidatePagination(limit, offset)
	if !v.IsValid() {
		zlog.Logger.Warn().Str("errors", v.ErrorMessage()).Msg("ItemService: invalid pagination params for history")
		return nil, fmt.Errorf("%s: %s", appErrors.ErrInvalidItemData, v.ErrorMessage())
	}

	_, err := s.itemRepo.GetByID(ctx, itemID)
	if err != nil {
		zlog.Logger.Warn().Str("id", itemID.String()).Msg("ItemService: item not found for history")
		return nil, err
	}

	history, err := s.itemRepo.GetHistory(ctx, itemID, filter, limit, offset)
	if err != nil {
		zlog.Logger.Error().Err(err).Str("item_id", itemID.String()).Msg("ItemService: failed to fetch item history")
		return nil, err
	}

	zlog.Logger.Debug().
		Str("item_id", itemID.String()).
		Int("count", len(history)).
		Msg("ItemService: item history fetched")
	return history, nil
}
