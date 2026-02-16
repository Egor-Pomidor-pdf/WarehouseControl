package handler

import (
	"context"
	"encoding/csv"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/dto"
	appErrors "github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/errors"
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/models"
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/service"
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/validator"
	"github.com/google/uuid"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)


func (h *Handler) CreateItem(c *ginext.Context) {
	ctx := c.Request.Context()
	userID := service.GetUserIDFromContext(ctx)
	role := service.GetRoleFromContext(ctx)

	if err := service.RequirePermission(role, "create_item"); err != nil {
		zlog.Logger.Warn().Str("action", "create_item").Str("role", string(role)).Msg("CreateItem: permission denied")
		c.AbortWithStatusJSON(http.StatusForbidden, ginext.H{"error": appErrors.ErrForbidden})
		return
	}

	var req dto.CreateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		zlog.Logger.Warn().Err(err).Msg("CreateItem: failed to decode request")
		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{"error": "invalid request body"})
		return
	}

	v := validator.New()
	v.ValidateCreateItemRequest(&req)
	if !v.IsValid() {
		zlog.Logger.Warn().Str("errors", v.ErrorMessage()).Msg("CreateItem: validation failed")
		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{"error": v.ErrorMessage()})
		return
	}

	item, err := h.itemService.CreateItem(ctx, userID, &req)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("CreateItem: failed to create item")
		c.AbortWithStatusJSON(http.StatusInternalServerError, ginext.H{"error": appErrors.ErrInternal})
		return
	}

	c.JSON(http.StatusCreated, item)
}

func (h *Handler) GetItem(c *ginext.Context) {
	ctx := c.Request.Context()
	role := service.GetRoleFromContext(ctx)

	if err := service.RequirePermission(role, "read_item"); err != nil {
		zlog.Logger.Warn().Str("action", "read_item").Str("role", string(role)).Msg("GetItem: permission denied")
		c.AbortWithStatusJSON(http.StatusForbidden, ginext.H{"error": appErrors.ErrForbidden})
		return
	}

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		zlog.Logger.Warn().Str("id", idStr).Msg("GetItem: invalid item id")
		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{"error": appErrors.ErrInvalidItemID})
		return
	}

	item, err := h.itemService.GetItem(ctx, id)
	if err != nil {
		if errors.Is(err, errors.New(appErrors.ErrItemNotFound)) ||
			errors.Is(err, context.DeadlineExceeded) {
			zlog.Logger.Warn().Str("id", id.String()).Msg("GetItem: item not found")
			c.AbortWithStatusJSON(http.StatusNotFound, ginext.H{"error": appErrors.ErrItemNotFound})
			return
		}
		zlog.Logger.Error().Err(err).Msg("GetItem: failed to get item")
		c.AbortWithStatusJSON(http.StatusInternalServerError, ginext.H{"error": appErrors.ErrInternal})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *Handler) ListItems(c *ginext.Context) {
	ctx := c.Request.Context()
	role := service.GetRoleFromContext(ctx)

	if err := service.RequirePermission(role, "read_item"); err != nil {
		zlog.Logger.Warn().Str("action", "read_item").Str("role", string(role)).Msg("ListItems: permission denied")
		c.AbortWithStatusJSON(http.StatusForbidden, ginext.H{"error": appErrors.ErrForbidden})
		return
	}

	limit := 10
	offset := 0

	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}
	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil {
			offset = parsed
		}
	}

	v := validator.New()
	v.ValidatePagination(limit, offset)
	if !v.IsValid() {
		zlog.Logger.Warn().Str("errors", v.ErrorMessage()).Msg("ListItems: invalid pagination")
		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{"error": v.ErrorMessage()})
		return
	}

	items, err := h.itemService.ListItems(ctx, limit, offset)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("ListItems: failed to list items")
		c.AbortWithStatusJSON(http.StatusInternalServerError, ginext.H{"error": appErrors.ErrInternal})
		return
	}

	c.JSON(http.StatusOK, items)
}

func (h *Handler) UpdateItem(c *ginext.Context) {
	ctx := c.Request.Context()
	userID := service.GetUserIDFromContext(ctx)
	role := service.GetRoleFromContext(ctx)

	if err := service.RequirePermission(role, "update_item"); err != nil {
		zlog.Logger.Warn().Str("action", "update_item").Str("role", string(role)).Msg("UpdateItem: permission denied")
		c.AbortWithStatusJSON(http.StatusForbidden, ginext.H{"error": appErrors.ErrForbidden})
		return
	}

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		zlog.Logger.Warn().Str("id", idStr).Msg("UpdateItem: invalid item id")
		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{"error": appErrors.ErrInvalidItemID})
		return
	}

	var req dto.UpdateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		zlog.Logger.Warn().Err(err).Msg("UpdateItem: failed to decode request")
		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{"error": "invalid request body"})
		return
	}

	v := validator.New()
	v.ValidateUpdateItemRequest(&req)
	if !v.IsValid() {
		zlog.Logger.Warn().Str("errors", v.ErrorMessage()).Msg("UpdateItem: validation failed")
		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{"error": v.ErrorMessage()})
		return
	}

	item, err := h.itemService.UpdateItem(ctx, userID, id, &req)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("UpdateItem: failed to update item")
		c.AbortWithStatusJSON(http.StatusInternalServerError, ginext.H{"error": appErrors.ErrInternal})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *Handler) DeleteItem(c *ginext.Context) {
	ctx := c.Request.Context()
	userID := service.GetUserIDFromContext(ctx)
	role := service.GetRoleFromContext(ctx)

	if err := service.RequirePermission(role, "delete_item"); err != nil {
		zlog.Logger.Warn().Str("action", "delete_item").Str("role", string(role)).Msg("DeleteItem: permission denied")
		c.AbortWithStatusJSON(http.StatusForbidden, ginext.H{"error": appErrors.ErrForbidden})
		return
	}

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		zlog.Logger.Warn().Str("id", idStr).Msg("DeleteItem: invalid item id")
		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{"error": appErrors.ErrInvalidItemID})
		return
	}

	if err := h.itemService.DeleteItem(ctx, userID, id); err != nil {
		zlog.Logger.Error().Err(err).Msg("DeleteItem: failed to delete item")
		c.AbortWithStatusJSON(http.StatusInternalServerError, ginext.H{"error": appErrors.ErrInternal})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) GetItemHistory(c *ginext.Context) {
	ctx := c.Request.Context()
	role := service.GetRoleFromContext(ctx)

	if err := service.RequirePermission(role, "view_history"); err != nil {
		zlog.Logger.Warn().Str("action", "view_history").Str("role", string(role)).Msg("GetItemHistory: permission denied")
		c.AbortWithStatusJSON(http.StatusForbidden, ginext.H{"error": appErrors.ErrForbidden})
		return
	}

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		zlog.Logger.Warn().Str("id", idStr).Msg("GetItemHistory: invalid item id")
		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{"error": appErrors.ErrInvalidItemID})
		return
	}

	limit := 10
	offset := 0
	format := c.Query("format")
	limitProvided := false

	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
			limitProvided = true
		}
	}
	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil {
			offset = parsed
		}
	}

	action := c.Query("action")
	userIDStr := c.Query("user_id")
	dateFromStr := c.Query("date_from")
	dateToStr := c.Query("date_to")

	var filter models.HistoryFilter
	if action != "" {
		if action != "created" && action != "updated" && action != "deleted" {
			zlog.Logger.Warn().Str("action", action).Msg("GetItemHistory: invalid action filter")
			c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{"error": "invalid action, use created|updated|deleted"})
			return
		}
		filter.Action = action
	}

	if userIDStr != "" {
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			zlog.Logger.Warn().Str("user_id", userIDStr).Msg("GetItemHistory: invalid user id")
			c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{"error": "invalid user_id"})
			return
		}
		filter.ChangedBy = &userID
	}

	if dateFromStr != "" {
		dateFrom, err := time.Parse("2006-01-02", dateFromStr)
		if err != nil {
			zlog.Logger.Warn().Str("date_from", dateFromStr).Msg("GetItemHistory: invalid date_from")
			c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{"error": "invalid date_from, use YYYY-MM-DD"})
			return
		}
		filter.DateFrom = &dateFrom
	}

	if dateToStr != "" {
		dateTo, err := time.Parse("2006-01-02", dateToStr)
		if err != nil {
			zlog.Logger.Warn().Str("date_to", dateToStr).Msg("GetItemHistory: invalid date_to")
			c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{"error": "invalid date_to, use YYYY-MM-DD"})
			return
		}
		dateTo = dateTo.Add(24 * time.Hour)
		filter.DateTo = &dateTo
	}

	if format == "csv" && !limitProvided {
		limit = 1000
	}

	if limit == 0 {
		limit = 10
	}

	v := validator.New()
	v.ValidatePagination(limit, offset)
	if !v.IsValid() {
		zlog.Logger.Warn().Str("errors", v.ErrorMessage()).Msg("GetItemHistory: invalid pagination")
		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{"error": v.ErrorMessage()})
		return
	}

	var filterPtr *models.HistoryFilter
	if filter.Action != "" || filter.ChangedBy != nil || filter.DateFrom != nil || filter.DateTo != nil {
		filterPtr = &filter
	}

	history, err := h.itemService.GetItemHistory(ctx, id, filterPtr, limit, offset)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("GetItemHistory: failed to get item history")
		c.AbortWithStatusJSON(http.StatusInternalServerError, ginext.H{"error": appErrors.ErrInternal})
		return
	}

	if format == "csv" {
		filename := "item_history_" + id.String() + ".csv"
		c.Header("Content-Type", "text/csv")
		c.Header("Content-Disposition", "attachment; filename=\""+filename+"\"")
		c.Status(http.StatusOK)
		cw := csv.NewWriter(c.Writer)
		_ = cw.Write([]string{"id", "item_id", "changed_by", "action", "changes", "created_at"})
		for _, hst := range history {
			_ = cw.Write([]string{
				hst.ID.String(),
				hst.ItemID.String(),
				hst.ChangedBy.String(),
				hst.Action,
				hst.Changes,
				hst.CreatedAt.Format(time.RFC3339),
			})
		}
		cw.Flush()
		return
	}

	c.JSON(http.StatusOK, history)
}
