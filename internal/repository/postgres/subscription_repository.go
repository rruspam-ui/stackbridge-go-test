// Package postgres implements service.SubscriptionRepository on top of GORM
// against the schema created by the SQL migrations in /migrations.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"stackbridge-go-test/internal/domain"
)

// SubscriptionRepository is the GORM-backed implementation of
// service.SubscriptionRepository.
type SubscriptionRepository struct {
	db *gorm.DB
}

// NewSubscriptionRepository builds a SubscriptionRepository backed by db.
func NewSubscriptionRepository(db *gorm.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

// Create inserts sub, populating its generated ID/CreatedAt/UpdatedAt.
func (r *SubscriptionRepository) Create(ctx context.Context, sub *domain.Subscription) error {
	if err := r.db.WithContext(ctx).Create(sub).Error; err != nil {
		return fmt.Errorf("create subscription: %w", err)
	}
	return nil
}

// GetByID returns the subscription with id, or domain.ErrNotFound.
func (r *SubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	var sub domain.Subscription
	if err := r.db.WithContext(ctx).First(&sub, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("get subscription: %w", err)
	}
	return &sub, nil
}

// Update persists changes to sub (identified by sub.ID), or returns domain.ErrNotFound.
func (r *SubscriptionRepository) Update(ctx context.Context, sub *domain.Subscription) error {
	res := r.db.WithContext(ctx).Save(sub)
	if res.Error != nil {
		return fmt.Errorf("update subscription: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// Delete removes the subscription with id, or returns domain.ErrNotFound.
func (r *SubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&domain.Subscription{}, "id = ?", id)
	if res.Error != nil {
		return fmt.Errorf("delete subscription: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// List returns a page of subscriptions matching filter, plus the total
// count of matching rows (ignoring pagination).
func (r *SubscriptionRepository) List(ctx context.Context, filter domain.ListFilter) ([]domain.Subscription, int64, error) {
	query := r.db.WithContext(ctx).Model(&domain.Subscription{})
	query = applyListFilter(query, filter)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count subscriptions: %w", err)
	}

	var items []domain.Subscription
	offset := (filter.Page - 1) * filter.PageSize
	if err := query.Order("created_at DESC").Limit(filter.PageSize).Offset(offset).Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("list subscriptions: %w", err)
	}

	return items, total, nil
}

func applyListFilter(query *gorm.DB, filter domain.ListFilter) *gorm.DB {
	if filter.UserID != nil {
		query = query.Where("user_id = ?", *filter.UserID)
	}
	if filter.ServiceName != nil {
		query = query.Where("service_name = ?", *filter.ServiceName)
	}
	return query
}

// FindOverlapping returns subscriptions matching filter's optional user_id /
// service_name filters whose [start_date, end_date-or-open] interval
// overlaps filter.From/filter.To. The exact per-month intersection math is
// computed by the service layer over this (typically small) result set.
func (r *SubscriptionRepository) FindOverlapping(ctx context.Context, filter domain.SummaryFilter) ([]domain.Subscription, error) {
	query := r.db.WithContext(ctx).Model(&domain.Subscription{}).
		Where("start_date <= ?", filter.To).
		Where("end_date IS NULL OR end_date >= ?", filter.From)

	if filter.UserID != nil {
		query = query.Where("user_id = ?", *filter.UserID)
	}
	if filter.ServiceName != nil {
		query = query.Where("service_name = ?", *filter.ServiceName)
	}

	var items []domain.Subscription
	if err := query.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("find overlapping subscriptions: %w", err)
	}
	return items, nil
}
