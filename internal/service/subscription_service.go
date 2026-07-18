// Package service holds the business logic for subscriptions: validation
// that isn't purely a wire-format concern, orchestration of repository
// calls, and the summary period/month arithmetic.
package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"stackbridge-go-test/internal/domain"
)

// SubscriptionRepository is the persistence port consumed by SubscriptionService.
type SubscriptionRepository interface {
	Create(ctx context.Context, sub *domain.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error)
	Update(ctx context.Context, sub *domain.Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter domain.ListFilter) ([]domain.Subscription, int64, error)
	FindOverlapping(ctx context.Context, filter domain.SummaryFilter) ([]domain.Subscription, error)
}

// SubscriptionService implements the subscription business logic.
type SubscriptionService struct {
	repo   SubscriptionRepository
	logger *slog.Logger
}

// NewSubscriptionService builds a SubscriptionService.
func NewSubscriptionService(repo SubscriptionRepository, logger *slog.Logger) *SubscriptionService {
	return &SubscriptionService{repo: repo, logger: logger}
}

// Create persists a new subscription.
func (s *SubscriptionService) Create(ctx context.Context, in domain.Subscription) (*domain.Subscription, error) {
	sub := domain.Subscription{
		ServiceName: in.ServiceName,
		Price:       in.Price,
		UserID:      in.UserID,
		StartDate:   in.StartDate,
		EndDate:     in.EndDate,
	}
	if err := s.repo.Create(ctx, &sub); err != nil {
		return nil, err
	}
	s.logger.Info("subscription created", "id", sub.ID, "user_id", sub.UserID)
	return &sub, nil
}

// Get returns the subscription with id.
func (s *SubscriptionService) Get(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

// Update replaces the mutable fields (service_name, price, start_date,
// end_date) of the subscription with id. user_id is not reassignable.
func (s *SubscriptionService) Update(ctx context.Context, id uuid.UUID, in domain.Subscription) (*domain.Subscription, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	existing.ServiceName = in.ServiceName
	existing.Price = in.Price
	existing.StartDate = in.StartDate
	existing.EndDate = in.EndDate

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}
	s.logger.Info("subscription updated", "id", existing.ID)
	return existing, nil
}

// Delete removes the subscription with id.
func (s *SubscriptionService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.logger.Info("subscription deleted", "id", id)
	return nil
}

// List returns a page of subscriptions matching filter, clamping
// pagination defaults/bounds.
func (s *SubscriptionService) List(ctx context.Context, filter domain.ListFilter) ([]domain.Subscription, int64, error) {
	if filter.Page < 1 {
		filter.Page = domain.DefaultPage
	}
	if filter.PageSize < 1 {
		filter.PageSize = domain.DefaultPageSize
	}
	if filter.PageSize > domain.MaxPageSize {
		filter.PageSize = domain.MaxPageSize
	}
	return s.repo.List(ctx, filter)
}

// Summary computes the total cost of subscriptions matching filter's
// user_id/service_name filters over filter.From..filter.To: for each
// matching subscription, the number of months it was active within the
// period is multiplied by its price, and the results are summed.
func (s *SubscriptionService) Summary(ctx context.Context, filter domain.SummaryFilter) (int64, error) {
	if filter.From.After(filter.To) {
		return 0, domain.ErrInvalidPeriod
	}

	subs, err := s.repo.FindOverlapping(ctx, filter)
	if err != nil {
		return 0, err
	}

	var total int64
	for _, sub := range subs {
		months := monthsInPeriod(sub.StartDate, sub.EndDate, filter.From, filter.To)
		total += int64(months) * int64(sub.Price)
	}
	return total, nil
}

// monthsInPeriod returns the number of whole months (inclusive) that
// [subStart, subEnd-or-open] overlaps with [from, to]. All inputs are
// expected to be first-of-month, UTC.
func monthsInPeriod(subStart time.Time, subEnd *time.Time, from, to time.Time) int {
	start := subStart
	if from.After(start) {
		start = from
	}

	end := to
	if subEnd != nil && subEnd.Before(end) {
		end = *subEnd
	}

	if end.Before(start) {
		return 0
	}

	return (end.Year()-start.Year())*12 + int(end.Month()-start.Month()) + 1
}
