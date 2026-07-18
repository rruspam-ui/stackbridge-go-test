// Package handler wires gin routes to the subscription business logic.
package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"stackbridge-go-test/internal/domain"
	"stackbridge-go-test/internal/pkg/monthyear"
	"stackbridge-go-test/internal/transport/http/dto"
	"stackbridge-go-test/internal/transport/http/response"
)

// SubscriptionService is the business-logic port consumed by SubscriptionHandler.
type SubscriptionService interface {
	Create(ctx context.Context, in domain.Subscription) (*domain.Subscription, error)
	Get(ctx context.Context, id uuid.UUID) (*domain.Subscription, error)
	Update(ctx context.Context, id uuid.UUID, in domain.Subscription) (*domain.Subscription, error)
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter domain.ListFilter) ([]domain.Subscription, int64, error)
	Summary(ctx context.Context, filter domain.SummaryFilter) (int64, error)
}

// SubscriptionHandler exposes the subscriptions REST API.
type SubscriptionHandler struct {
	service SubscriptionService
	logger  *slog.Logger
}

// NewSubscriptionHandler builds a SubscriptionHandler.
func NewSubscriptionHandler(service SubscriptionService, logger *slog.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{service: service, logger: logger}
}

// Create godoc
// @Summary      Create subscription
// @Description  Create a new user subscription record
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        request body dto.CreateSubscriptionRequest true "Subscription payload"
// @Success      201 {object} dto.SubscriptionResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /subscriptions [post]
func (h *SubscriptionHandler) Create(c *gin.Context) {
	var req dto.CreateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	sub, err := req.ToDomain()
	if err != nil {
		response.ValidationError(c, err)
		return
	}

	created, err := h.service.Create(c.Request.Context(), sub)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, dto.FromDomain(*created))
}

// Get godoc
// @Summary      Get subscription
// @Description  Get a single subscription by id
// @Tags         subscriptions
// @Produce      json
// @Param        id path string true "Subscription ID (UUID)"
// @Success      200 {object} dto.SubscriptionResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Router       /subscriptions/{id} [get]
func (h *SubscriptionHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, fmt.Errorf("invalid id: %w", err))
		return
	}

	sub, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.FromDomain(*sub))
}

// Update godoc
// @Summary      Update subscription
// @Description  Update service_name/price/start_date/end_date of a subscription
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id path string true "Subscription ID (UUID)"
// @Param        request body dto.UpdateSubscriptionRequest true "Updated fields"
// @Success      200 {object} dto.SubscriptionResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Router       /subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, fmt.Errorf("invalid id: %w", err))
		return
	}

	var req dto.UpdateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	sub, err := req.ToDomain()
	if err != nil {
		response.ValidationError(c, err)
		return
	}

	updated, err := h.service.Update(c.Request.Context(), id, sub)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.FromDomain(*updated))
}

// Delete godoc
// @Summary      Delete subscription
// @Tags         subscriptions
// @Param        id path string true "Subscription ID (UUID)"
// @Success      204 "No Content"
// @Failure      400 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Router       /subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, fmt.Errorf("invalid id: %w", err))
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// List godoc
// @Summary      List subscriptions
// @Description  List subscriptions, optionally filtered by user_id/service_name, paginated
// @Tags         subscriptions
// @Produce      json
// @Param        user_id      query string false "filter by user id"
// @Param        service_name query string false "filter by service name"
// @Param        page         query int    false "page number, default 1"
// @Param        page_size    query int    false "page size, default 20, max 100"
// @Success      200 {object} dto.ListSubscriptionsResponse
// @Failure      400 {object} dto.ErrorResponse
// @Router       /subscriptions [get]
func (h *SubscriptionHandler) List(c *gin.Context) {
	filter := domain.ListFilter{Page: domain.DefaultPage, PageSize: domain.DefaultPageSize}

	if v := c.Query("user_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			response.ValidationError(c, fmt.Errorf("invalid user_id: %w", err))
			return
		}
		filter.UserID = &id
	}

	if v := c.Query("service_name"); v != "" {
		filter.ServiceName = &v
	}

	if v := c.Query("page"); v != "" {
		page, err := strconv.Atoi(v)
		if err != nil || page < 1 {
			response.ValidationError(c, fmt.Errorf("invalid page: must be a positive integer"))
			return
		}
		filter.Page = page
	}

	if v := c.Query("page_size"); v != "" {
		pageSize, err := strconv.Atoi(v)
		if err != nil || pageSize < 1 || pageSize > domain.MaxPageSize {
			response.ValidationError(c, fmt.Errorf("invalid page_size: must be between 1 and %d", domain.MaxPageSize))
			return
		}
		filter.PageSize = pageSize
	}

	items, total, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.ListSubscriptionsResponse{
		Items:    dto.FromDomainList(items),
		Page:     filter.Page,
		PageSize: filter.PageSize,
		Total:    total,
	})
}

// Summary godoc
// @Summary      Total cost of subscriptions over a period
// @Description  Sums price × months-active-in-period across subscriptions matching the optional user_id/service_name filters
// @Tags         subscriptions
// @Produce      json
// @Param        from         query string true  "period start, MM-YYYY"
// @Param        to           query string true  "period end, MM-YYYY"
// @Param        user_id      query string false "filter by user id"
// @Param        service_name query string false "filter by service name"
// @Success      200 {object} dto.SummaryResponse
// @Failure      400 {object} dto.ErrorResponse
// @Router       /subscriptions/summary [get]
func (h *SubscriptionHandler) Summary(c *gin.Context) {
	from, err := parseRequiredMonthYear(c, "from")
	if err != nil {
		response.ValidationError(c, err)
		return
	}

	to, err := parseRequiredMonthYear(c, "to")
	if err != nil {
		response.ValidationError(c, err)
		return
	}

	filter := domain.SummaryFilter{From: from, To: to}

	var userIDStr, serviceNameStr *string
	if v := c.Query("user_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			response.ValidationError(c, fmt.Errorf("invalid user_id: %w", err))
			return
		}
		filter.UserID = &id
		userIDStr = &v
	}

	if v := c.Query("service_name"); v != "" {
		filter.ServiceName = &v
		serviceNameStr = &v
	}

	total, err := h.service.Summary(c.Request.Context(), filter)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.SummaryResponse{
		Total:       total,
		From:        c.Query("from"),
		To:          c.Query("to"),
		UserID:      userIDStr,
		ServiceName: serviceNameStr,
	})
}

func (h *SubscriptionHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		response.NotFound(c, err)
	case errors.Is(err, domain.ErrInvalidPeriod):
		response.ValidationError(c, err)
	default:
		h.logger.Error("internal error", "err", err)
		response.InternalError(c)
	}
}

func parseRequiredMonthYear(c *gin.Context, param string) (time.Time, error) {
	v := c.Query(param)
	if v == "" {
		return time.Time{}, fmt.Errorf("%s is required, expected format MM-YYYY", param)
	}
	return monthyear.Parse(v)
}
