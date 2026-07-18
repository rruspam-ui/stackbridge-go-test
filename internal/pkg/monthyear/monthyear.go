// Package monthyear converts between the API's "MM-YYYY" wire format and
// time.Time. It is the only place in the codebase aware of that string
// format — domain, service and repository layers work with time.Time only.
package monthyear

import (
	"fmt"
	"time"
)

// Layout is the wire format used by the API for month/year values, e.g. "07-2025".
const Layout = "01-2006"

// Parse parses s as "MM-YYYY" and returns the first day of that month, UTC.
func Parse(s string) (time.Time, error) {
	t, err := time.Parse(Layout, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid month-year %q, expected format MM-YYYY: %w", s, err)
	}
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), nil
}

// Format renders t as "MM-YYYY".
func Format(t time.Time) string {
	return t.UTC().Format(Layout)
}
