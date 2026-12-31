// AI written start

package internal

// This file contains the query parameters of the GET endpoints.
//
// Zero values (nil, "", 0) mean "not set", so the API uses its default.
// Values that go in the path, like the ID in /ships/{id}, are not included.
// Endpoints that are not mentioned here take no query parameters.
//
// The url tags follow the format of github.com/google/go-querystring.

// -----------------------------------------------------------------------------
// Shared parameters
// -----------------------------------------------------------------------------

// PageParams selects a part of a Page.
//
// It is all that these endpoints take:
//   - GET /ships/changes
//   - GET /users/{slack_id}/ships
//   - GET /me/ships
//   - GET /webhooks/{id}/deliveries
type PageParams struct {
	Limit  int    `url:"limit,omitempty"`  // 1 to 100, 50 by default.
	Cursor string `url:"cursor,omitempty"` // Pagination.NextCursor of the previous page.
}

// Range limits a value from one or both sides, like hours[gte]=10.
// For an exact number, set GTE and LTE to the same value.
type Range[T any] struct {
	GTE *T `url:"gte,omitempty"` // At least.
	GT  *T `url:"gt,omitempty"`  // More than.
	LTE *T `url:"lte,omitempty"` // At most.
	LT  *T `url:"lt,omitempty"`  // Less than.
}

// ShipFilters narrows down a list of ships.
// Filters with several values match any of them.
type ShipFilters struct {
	Programs        []string       `url:"program,comma,omitempty"` // Names or IDs. Put "-" in front to leave one out.
	Countries       []string       `url:"country,comma,omitempty"` // Two-letter codes.
	SlackIDs        []string       `url:"slack_id,comma,omitempty"`
	GitHubUsernames []string       `url:"github_username,comma,omitempty"`
	CodeHosts       []string       `url:"code_host,comma,omitempty"` // Like github.com.
	ApprovedAt      Range[string]  `url:"approved_at"`               // YYYY-MM-DD.
	UpdatedAt       Range[string]  `url:"updated_at"`                // YYYY-MM-DD.
	Hours           Range[float64] `url:"hours"`
	GitHubStars     Range[int]     `url:"github_stars"`
	HasDemo         *bool          `url:"has_demo,omitempty"`
	HasScreenshot   *bool          `url:"has_screenshot,omitempty"`
}

// -----------------------------------------------------------------------------
// Ships
// -----------------------------------------------------------------------------

// ShipsParams is for GET /ships.
type ShipsParams struct {
	PageParams
	ShipFilters
	Sort  ShipSort  `url:"sort,omitempty"`  // SortApprovedAt by default.
	Order SortOrder `url:"order,omitempty"` // OrderDescending by default.
}

type ShipSort string

const (
	SortApprovedAt  ShipSort = "approved_at"
	SortUpdatedAt   ShipSort = "updated_at"
	SortHours       ShipSort = "hours"
	SortGitHubStars ShipSort = "github_stars"
)

// SortOrder is the sort direction. Blank values are always last.
type SortOrder string

const (
	OrderAscending  SortOrder = "asc"
	OrderDescending SortOrder = "desc"
)

// ShipLookupParams is for GET /ships/lookup.
type ShipLookupParams struct {
	CodeURL string `url:"code_url"` // Required.
}

// ScreenshotParams is for GET /ships/{id}/screenshots/{index}.
type ScreenshotParams struct {
	Size ScreenshotSize `url:"size,omitempty"`
}

type ScreenshotSize string

const (
	ScreenshotSmall ScreenshotSize = "small"
	ScreenshotLarge ScreenshotSize = "large"
	ScreenshotFull  ScreenshotSize = "full"
)

// -----------------------------------------------------------------------------
// Search
// -----------------------------------------------------------------------------

// SearchParams is for GET /search, which uses page numbers, not cursors.
type SearchParams struct {
	ShipFilters
	Query   string `url:"q"`                  // Required, up to 200 characters. Can contain user:name or slack:id.
	Page    int    `url:"page,omitempty"`     // 1 to 100, 1 by default.
	PerPage int    `url:"per_page,omitempty"` // 1 to 100, 20 by default.
}

// AutocompleteParams is for GET /autocomplete.
type AutocompleteParams struct {
	Query string           `url:"q"`               // Required, up to 64 characters.
	Type  AutocompleteType `url:"type"`            // Required.
	Limit int              `url:"limit,omitempty"` // 1 to 25, 10 by default.
}

// AutocompleteType says what to suggest.
// It is not the same as SuggestionType, which describes a result.
type AutocompleteType string

const (
	AutocompleteUser    AutocompleteType = "user"
	AutocompleteProgram AutocompleteType = "program"
	AutocompleteProject AutocompleteType = "project"
)

// -----------------------------------------------------------------------------
// Users
// -----------------------------------------------------------------------------

// UserLookupParams is for GET /users/lookup.
type UserLookupParams struct {
	GitHubUsername string `url:"github_username"` // Required.
}

// -----------------------------------------------------------------------------
// Statistics and fines
// -----------------------------------------------------------------------------

// TimeseriesParams is for GET /stats/timeseries.
type TimeseriesParams struct {
	Interval Interval `url:"interval,omitempty"` // IntervalMonth by default.
	Program  string   `url:"program,omitempty"`  // Name or ID.
}

// Interval is the length of each Period.
type Interval string

const (
	IntervalDay   Interval = "day"
	IntervalWeek  Interval = "week"
	IntervalMonth Interval = "month"
)

// FinesParams is for GET /fines.
type FinesParams struct {
	PageParams
	Program string        `url:"program,omitempty"` // Name or ID.
	Date    Range[string] `url:"date"`              // YYYY-MM-DD.
}

// AI written end
