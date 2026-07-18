// Package dto holds the HTTP request/response shapes for the subscriptions
// API, and their conversion to/from internal/domain types. This is the only
// layer aware of the "MM-YYYY" wire format for dates.
package dto

import (
	"time"

	"github.com/google/uuid"

	"stackbridge-go-test/internal/domain"
	"stackbridge-go-test/internal/pkg/monthyear"
)

// CreateSubscriptionRequest is the body of POST /subscriptions.
type CreateSubscriptionRequest struct {
	ServiceName string `json:"service_name" binding:"required,max=255" example:"Yandex Plus"`
	Price       int    `json:"price" binding:"min=0" example:"400"`
	UserID      string `json:"user_id" binding:"required,uuid" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   string `json:"start_date" binding:"required" example:"07-2025"`
	EndDate     string `json:"end_date,omitempty" example:"12-2025"`
}

// UpdateSubscriptionRequest is the body of PUT /subscriptions/{id}. user_id
// is intentionally not reassignable.
type UpdateSubscriptionRequest struct {
	ServiceName string `json:"service_name" binding:"required,max=255" example:"Yandex Plus"`
	Price       int    `json:"price" binding:"min=0" example:"400"`
	StartDate   string `json:"start_date" binding:"required" example:"07-2025"`
	EndDate     string `json:"end_date,omitempty" example:"12-2025"`
}

// SubscriptionResponse is the JSON representation of a subscription record.
type SubscriptionResponse struct {
	ID          string  `json:"id" example:"5f8d0d55-1c3d-4b6a-8f0a-1234567890ab"`
	ServiceName string  `json:"service_name" example:"Yandex Plus"`
	Price       int     `json:"price" example:"400"`
	UserID      string  `json:"user_id" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   string  `json:"start_date" example:"07-2025"`
	EndDate     *string `json:"end_date,omitempty" example:"12-2025"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

// ListSubscriptionsResponse is the body of GET /subscriptions.
type ListSubscriptionsResponse struct {
	Items    []SubscriptionResponse `json:"items"`
	Page     int                    `json:"page" example:"1"`
	PageSize int                    `json:"page_size" example:"20"`
	Total    int64                  `json:"total" example:"42"`
}

// SummaryResponse is the body of GET /subscriptions/summary.
type SummaryResponse struct {
	Total       int64   `json:"total" example:"4800"`
	From        string  `json:"from" example:"01-2025"`
	To          string  `json:"to" example:"12-2025"`
	UserID      *string `json:"user_id,omitempty"`
	ServiceName *string `json:"service_name,omitempty"`
}

// ErrorResponse is the shared error body for all non-2xx responses.
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

// ErrorBody carries a machine-readable code and a human-readable message.
type ErrorBody struct {
	Code    string `json:"code" example:"VALIDATION_ERROR"`
	Message string `json:"message" example:"start_date must be in MM-YYYY format"`
}

// ToDomain converts a CreateSubscriptionRequest into a domain.Subscription.
// Validation of individual fields is assumed to have already happened via
// gin binding tags; this only parses the date/UUID formats.
func (r CreateSubscriptionRequest) ToDomain() (domain.Subscription, error) {
	userID, err := uuid.Parse(r.UserID)
	if err != nil {
		return domain.Subscription{}, err
	}

	startDate, err := monthyear.Parse(r.StartDate)
	if err != nil {
		return domain.Subscription{}, err
	}

	endDate, err := parseOptionalMonthYear(r.EndDate)
	if err != nil {
		return domain.Subscription{}, err
	}
	if endDate != nil && endDate.Before(startDate) {
		return domain.Subscription{}, domain.ErrInvalidPeriod
	}

	return domain.Subscription{
		ServiceName: r.ServiceName,
		Price:       r.Price,
		UserID:      userID,
		StartDate:   startDate,
		EndDate:     endDate,
	}, nil
}

// ToDomain converts an UpdateSubscriptionRequest into a domain.Subscription
// (ID/UserID/timestamps are filled in by the caller).
func (r UpdateSubscriptionRequest) ToDomain() (domain.Subscription, error) {
	startDate, err := monthyear.Parse(r.StartDate)
	if err != nil {
		return domain.Subscription{}, err
	}

	endDate, err := parseOptionalMonthYear(r.EndDate)
	if err != nil {
		return domain.Subscription{}, err
	}
	if endDate != nil && endDate.Before(startDate) {
		return domain.Subscription{}, domain.ErrInvalidPeriod
	}

	return domain.Subscription{
		ServiceName: r.ServiceName,
		Price:       r.Price,
		StartDate:   startDate,
		EndDate:     endDate,
	}, nil
}

// FromDomain converts a domain.Subscription into its response DTO.
func FromDomain(sub domain.Subscription) SubscriptionResponse {
	var endDate *string
	if sub.EndDate != nil {
		formatted := monthyear.Format(*sub.EndDate)
		endDate = &formatted
	}

	return SubscriptionResponse{
		ID:          sub.ID.String(),
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserID:      sub.UserID.String(),
		StartDate:   monthyear.Format(sub.StartDate),
		EndDate:     endDate,
		CreatedAt:   sub.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   sub.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

// FromDomainList converts a slice of domain.Subscription into response DTOs.
func FromDomainList(subs []domain.Subscription) []SubscriptionResponse {
	items := make([]SubscriptionResponse, 0, len(subs))
	for _, sub := range subs {
		items = append(items, FromDomain(sub))
	}
	return items
}

func parseOptionalMonthYear(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := monthyear.Parse(s)
	if err != nil {
		return nil, err
	}
	return &t, nil
}
