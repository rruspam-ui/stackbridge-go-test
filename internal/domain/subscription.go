package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Sentinel errors translated by the transport layer into HTTP responses.
var (
	ErrNotFound      = errors.New("subscription not found")
	ErrInvalidPeriod = errors.New("from must not be after to")
)

// Pagination defaults/bounds for ListFilter, shared by the transport layer
// (query-param defaulting) and the service layer (defensive clamping).
const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// Subscription is the persistence and business entity for a user's online
// subscription. StartDate/EndDate are always normalized to the first day of
// the month (UTC) — the wire format "MM-YYYY" is handled exclusively by the
// transport layer via internal/pkg/monthyear.
type Subscription struct {
	ID          uuid.UUID  `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ServiceName string     `gorm:"column:service_name;type:varchar(255);not null" json:"service_name"`
	Price       int        `gorm:"column:price;not null" json:"price"`
	UserID      uuid.UUID  `gorm:"column:user_id;type:uuid;not null" json:"user_id"`
	StartDate   time.Time  `gorm:"column:start_date;type:date;not null" json:"start_date"`
	EndDate     *time.Time `gorm:"column:end_date;type:date" json:"end_date,omitempty"`
	CreatedAt   time.Time  `gorm:"column:created_at;not null;autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at;not null;autoUpdateTime" json:"updated_at"`
}

// TableName pins the GORM model to the table created by the SQL migrations.
func (Subscription) TableName() string { return "subscriptions" }

// ListFilter narrows the List query; nil pointers mean "no filter".
type ListFilter struct {
	UserID      *uuid.UUID
	ServiceName *string
	Page        int
	PageSize    int
}

// SummaryFilter narrows the Summary query. From/To are inclusive,
// first-of-month, UTC.
type SummaryFilter struct {
	From        time.Time
	To          time.Time
	UserID      *uuid.UUID
	ServiceName *string
}
