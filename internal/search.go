package internal

import (
	"context"
)

func (c *Client) LoadSearch(ctx context.Context, params SearchParams) (SearchPage, error) {
	return c.loadParameterized[SearchPage](ctx, "/search", params)
}

func (c *Client) LoadAutocomplete(ctx context.Context, params AutocompleteParams) ([]Suggestion, error) {
	res, err := c.loadParameterized[Response[[]Suggestion]](ctx, "/autocomplete", params)

	return res.Data, err
}
