package handler

import (
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/config"
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/service"
)


type Handler struct {
	itemService service.ItemService
	userService service.UserService
	cfg config.HandlerConfig
}

// NewHandler конструктор Handler
func NewHandler(itemService service.ItemService, userService service.UserService, cfg config.HandlerConfig) *Handler {
	return &Handler{
		itemService: itemService,
		userService: userService,
		cfg: cfg,
	}
}