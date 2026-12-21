// Package dbutil holds database helpers shared by the services: error translation, list paging and filters.
package dbutil

type BaseFilter struct {
	Page      int
	Limit     int
	SortBy    string
	SortOrder string
}

// Sort directions.
const (
	SortAsc  = "asc"
	SortDesc = "desc"
)

// Pagination bounds.
const (
	DefaultLimit = 20
	MaxLimit     = 100
)

// EffectiveLimit returns Limit, defaulted when unset and capped at MaxLimit.
func (f *BaseFilter) EffectiveLimit() int {
	if f.Limit == -1 {
		return -1
	}
	if f.Limit <= 0 {
		return DefaultLimit
	}
	return min(f.Limit, MaxLimit)
}

// Offset returns the number of rows to skip for the requested page.
func (f *BaseFilter) Offset() int {
	return (max(f.Page, 1) - 1) * f.EffectiveLimit()
}

// Normalized ensures the filter has valid values, defaulting when necessary.
func (f *BaseFilter) Normalized(defaultSortBy string) {
	f.Page = max(f.Page, 1)
	f.Limit = f.EffectiveLimit()
	if f.SortBy == "" {
		f.SortBy = defaultSortBy
	}
	if f.SortOrder == "" {
		f.SortOrder = SortDesc
	}
}
