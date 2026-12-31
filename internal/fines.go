package internal

import "context"

func LoadFines(ctx context.Context, params FinesParams, apiKey string) (Page[Fine], error) {
	return loadParameterized[Page[Fine]](ctx, "/ships", params, apiKey)
}
