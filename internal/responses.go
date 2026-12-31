// AI written start

// Package internal contains the types returned by the Ships API (v2).
//
// Pointer fields can be null in the API, so check them for nil before use.
//
// API reference: https://ships.hackclub.com/docs
package internal

import (
	"encoding/json"
	"time"
)

// -----------------------------------------------------------------------------
// Response wrappers
// -----------------------------------------------------------------------------

// Response wraps every successful response that has no pagination.
//
// Examples: Response[Ship] for one ship, Response[[]Mention] for a list.
type Response[T any] struct {
	Data T `json:"data"`
}

// Page is a list that is read with a cursor.
//
// Example: Page[Ship] for GET /ships.
type Page[T any] struct {
	Data       []T        `json:"data"`
	Pagination Pagination `json:"pagination"`
}

// Pagination says how to get the next page of a Page.
type Pagination struct {
	NextCursor *string `json:"next_cursor"` // Send as the "cursor" parameter.
	HasMore    bool    `json:"has_more"`
}

// SearchPage is returned by GET /search, which uses page numbers, not cursors.
type SearchPage struct {
	Data       []SearchResult   `json:"data"`
	Pagination SearchPagination `json:"pagination"`
}

type SearchPagination struct {
	Page    int `json:"page"`
	PerPage int `json:"per_page"`
	Total   int `json:"total"`
}

// -----------------------------------------------------------------------------
// Errors
// -----------------------------------------------------------------------------

// ErrorResponse is the body of every failed request.
type ErrorResponse struct {
	Error ErrorDetails `json:"error"`
}

type ErrorDetails struct {
	Code      ErrorCode `json:"code"`    // Stable, safe to compare against.
	Message   string    `json:"message"` // For people, the wording can change.
	Param     *string   `json:"param"`   // The parameter that caused the error.
	RequestID *string   `json:"request_id"`
}

type ErrorCode string

const (
	ErrorInvalidParameter ErrorCode = "invalid_parameter"
	ErrorUnauthenticated  ErrorCode = "unauthenticated"
	ErrorForbidden        ErrorCode = "forbidden"
	ErrorNotFound         ErrorCode = "not_found"
	ErrorValidationFailed ErrorCode = "validation_failed"
	ErrorRateLimited      ErrorCode = "rate_limited"
	ErrorInternal         ErrorCode = "internal"
	ErrorUnavailable      ErrorCode = "unavailable"
)

// -----------------------------------------------------------------------------
// Ships
// -----------------------------------------------------------------------------

// Ship is a project that was shipped to a Hack Club program.
type Ship struct {
	ID               string       `json:"id"`   // Airtable record ID.
	Name             *string      `json:"name"` // Repository name.
	Description      *string      `json:"description"`
	Program          *Program     `json:"program"`
	CodeURL          *string      `json:"code_url"`           // As it was submitted.
	CanonicalCodeURL *string      `json:"canonical_code_url"` // The same for every spelling of one URL.
	DemoURL          *string      `json:"demo_url"`
	Archive          Archive      `json:"archive"`
	Screenshots      []Screenshot `json:"screenshots"`
	Author           Author       `json:"author"`
	Country          *Country     `json:"country"`
	Hours            *float64     `json:"hours"` // Approved hours.
	GitHubStars      int          `json:"github_stars"`
	ApprovedAt       *time.Time   `json:"approved_at"`
	CreatedAt        time.Time    `json:"created_at"` // When Ships first saw it.
	UpdatedAt        time.Time    `json:"updated_at"`
}

// Program identifies a Hack Club program. See ProgramStats for its totals.
type Program struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Archive links to the archived copies of a ship.
type Archive struct {
	CodeURL *string `json:"code_url"`
	DemoURL *string `json:"demo_url"`
}

type Screenshot struct {
	URL    string `json:"url"` // Permanent link that redirects to the image.
	Width  *int   `json:"width"`
	Height *int   `json:"height"`
}

// Author is the person who shipped a project.
// DisplayName and SlackID are only known for people who signed in to Ships.
type Author struct {
	DisplayName          *string               `json:"display_name"`
	SlackID              *string               `json:"slack_id"`
	GitHubUsername       *string               `json:"github_username"`
	GitHubUsernameSource *GitHubUsernameSource `json:"github_username_source"`
}

// GitHubUsernameSource says where an author's GitHub username came from.
type GitHubUsernameSource string

const (
	GitHubUsernameFromAirtable GitHubUsernameSource = "airtable"
	// The repository's owner, who isn't always the author.
	GitHubUsernameFromCodeURL GitHubUsernameSource = "code_url"
)

type Country struct {
	Code *string `json:"code"` // ISO 3166 code, nil if the name wasn't recognized.
	Name string  `json:"name"`
}

// SearchResult is a Ship with a search score.
type SearchResult struct {
	Ship
	Score float64 `json:"score"` // Higher is better. Only comparable within one search.
}

// Lookup says whether a project was already shipped.
type Lookup struct {
	CodeURL          string    `json:"code_url"`           // The URL you asked for.
	CanonicalCodeURL string    `json:"canonical_code_url"` // The URL that was compared.
	Exists           bool      `json:"exists"`
	Ships            []Ship    `json:"ships"`   // Every time it was shipped, to any program.
	Related          []Ship    `json:"related"` // Up to 20 ships from elsewhere in the same repository.
	SyncedAt         time.Time `json:"synced_at"`
}

// Change is one entry in the feed of changed ships.
type Change struct {
	Type ChangeType `json:"type"`
	ID   string     `json:"id"`
	Ship *Ship      `json:"ship"` // Optional, can be missing.
}

type ChangeType string

const (
	ChangeUpsert ChangeType = "upsert" // Created or updated.
	ChangeRemove ChangeType = "remove"
)

// Mention is a place where a ship was mentioned online.
type Mention struct {
	Source          *string  `json:"source"`
	Date            *string  `json:"date"`
	Headline        *string  `json:"headline"`
	URL             *string  `json:"url"`
	EngagementCount *float64 `json:"engagement_count"`
	EngagementType  *string  `json:"engagement_type"`
}

// Suggestion is one autocomplete result.
type Suggestion struct {
	Type  SuggestionType `json:"type"` // Says what Value is.
	Value string         `json:"value"`
	Label string         `json:"label"` // The text to show.
	Ships int            `json:"ships"`
}

type SuggestionType string

const (
	SuggestionGitHubUsername   SuggestionType = "github_username"
	SuggestionSlackID          SuggestionType = "slack_id"
	SuggestionProgram          SuggestionType = "program"
	SuggestionCanonicalCodeURL SuggestionType = "canonical_code_url"
)

// -----------------------------------------------------------------------------
// Users
// -----------------------------------------------------------------------------

// User summarizes everything one person shipped.
type User struct {
	SlackID         *string        `json:"slack_id"`
	DisplayName     *string        `json:"display_name"`
	Ambiguous       bool           `json:"ambiguous"` // Whether several Slack accounts match.
	SlackAccounts   []SlackAccount `json:"slack_accounts"`
	GitHubUsernames []string       `json:"github_usernames"`
	Programs        []UserProgram  `json:"programs"`
	Totals          UserTotals     `json:"totals"`
	FirstApprovedAt *time.Time     `json:"first_approved_at"`
	LastApprovedAt  *time.Time     `json:"last_approved_at"`
}

type SlackAccount struct {
	SlackID     string  `json:"slack_id"`
	DisplayName *string `json:"display_name"`
	Ships       int     `json:"ships"`
}

// UserProgram is what one person shipped to one program.
type UserProgram struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Ships int     `json:"ships"`
	Hours float64 `json:"hours"`
}

type UserTotals struct {
	Ships       int     `json:"ships"`
	Hours       float64 `json:"hours"`
	GitHubStars int     `json:"github_stars"`
}

// Me is the owner of the API key that made the request.
type Me struct {
	Email       *string `json:"email"`
	SlackID     *string `json:"slack_id"`
	DisplayName *string `json:"display_name"`
	Key         APIKey  `json:"key"`
}

// APIKey describes an API key. It does not contain the key itself.
type APIKey struct {
	Name      string     `json:"name"`
	Scopes    []string   `json:"scopes"`
	ExpiresAt *time.Time `json:"expires_at"`
}

// -----------------------------------------------------------------------------
// Programs and statistics
// -----------------------------------------------------------------------------

// ProgramStats is a program with its totals.
type ProgramStats struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	Ships           int        `json:"ships"`
	Hours           float64    `json:"hours"`
	Shippers        int        `json:"shippers"` // Number of different people.
	FirstApprovedAt *time.Time `json:"first_approved_at"`
	LastApprovedAt  *time.Time `json:"last_approved_at"`
}

// ProgramDetails is a ProgramStats with the countries its ships come from.
type ProgramDetails struct {
	ProgramStats
	Countries []CountryStats `json:"countries"`
}

type CountryStats struct {
	Code     string  `json:"code"`
	Name     string  `json:"name"`
	Ships    int     `json:"ships"`
	Hours    float64 `json:"hours"`
	Shippers int     `json:"shippers"`
}

// Stats holds the totals for all of Ships, by program and by country.
type Stats struct {
	Totals    StatsTotals    `json:"totals"`
	Programs  []ProgramStats `json:"programs"`
	Countries []CountryStats `json:"countries"`
}

type StatsTotals struct {
	Ships       int     `json:"ships"`
	Hours       float64 `json:"hours"`
	GitHubStars int     `json:"github_stars"`
	Shippers    int     `json:"shippers"`
	Programs    int     `json:"programs"`
	Countries   int     `json:"countries"`
}

// Period is one point in the ships-over-time statistics.
type Period struct {
	Period   string  `json:"period"` // First day, as YYYY-MM-DD.
	Ships    int     `json:"ships"`
	Hours    float64 `json:"hours"`
	Shippers int     `json:"shippers"`
}

// Status says how fresh the data is.
type Status struct {
	Ready          bool       `json:"ready"` // Whether the first sync has finished.
	LastSyncedAt   *time.Time `json:"last_synced_at"`
	LastFullSyncAt *time.Time `json:"last_full_sync_at"`
	Ships          int        `json:"ships"`
}

// -----------------------------------------------------------------------------
// Fines
// -----------------------------------------------------------------------------

type Fine struct {
	ID            string        `json:"id"`           // HCB transaction ID.
	AmountCents   int           `json:"amount_cents"` // Negative when money went back to a program.
	Memo          string        `json:"memo"`
	Date          string        `json:"date"` // YYYY-MM-DD.
	Program       *Program      `json:"program"`
	PossibleShips []RemovedShip `json:"possible_ships"` // A guess: ships removed within a day of the fine.
}

type RemovedShip struct {
	ID        string    `json:"id"`
	CodeURL   *string   `json:"code_url"`
	RemovedAt time.Time `json:"removed_at"`
}

// -----------------------------------------------------------------------------
// Webhooks
// -----------------------------------------------------------------------------
//
// Not implemented, nice to have for future tm

type Webhook struct {
	ID        int            `json:"id"`
	URL       *string        `json:"url"`
	SlackDM   bool           `json:"slack_dm"` // Whether events are sent as a Slack DM instead.
	Events    []WebhookEvent `json:"events"`
	Scope     WebhookScope   `json:"scope"`
	Program   *string        `json:"program"` // Program ID.
	Active    bool           `json:"active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// WebhookWithSecret is returned when a webhook is created.
type WebhookWithSecret struct {
	Webhook
	Secret string `json:"secret"` // Used to check the Ships-Signature header.
}

type WebhookEvent string

const (
	EventShipApproved WebhookEvent = "ship.approved"
	EventShipUpdated  WebhookEvent = "ship.updated"
	EventShipRemoved  WebhookEvent = "ship.removed"
)

// WebhookScope says whose ships a webhook reports.
type WebhookScope string

const (
	ScopeMine WebhookScope = "mine"
	ScopeAll  WebhookScope = "all"
)

// Delivery is one event sent to a webhook, including any retries.
type Delivery struct {
	ID            string          `json:"id"` // Also in the Ships-Delivery header.
	Event         string          `json:"event"`
	Status        DeliveryStatus  `json:"status"`
	Attempts      int             `json:"attempts"`
	ResponseCode  *int            `json:"response_code"`
	Error         *string         `json:"error"`
	Payload       json.RawMessage `json:"payload"` // The JSON that was sent, left undecoded.
	LastAttemptAt *time.Time      `json:"last_attempt_at"`
	CreatedAt     time.Time       `json:"created_at"`
}

type DeliveryStatus string

const (
	DeliveryPending   DeliveryStatus = "pending"
	DeliverySucceeded DeliveryStatus = "succeeded"
	DeliveryFailed    DeliveryStatus = "failed"
)

// AI written end
