package internal

import (
	"context"
)

func LoadSearch(ctx context.Context, params SearchParams, apiKey string) (SearchPage, error) {
	return loadParameterized[SearchPage](ctx, "/search", params, apiKey)
}

func LoadAutocomplete(ctx context.Context, params AutocompleteParams, apiKey string) ([]Suggestion, error) {
	res, err := loadParameterized[Response[[]Suggestion]](ctx, "/autocomplete", params, apiKey)
	if err != nil {
		return []Suggestion{}, err
	}

	return res.Data, nil
}
