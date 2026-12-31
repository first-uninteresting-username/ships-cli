package internal

import (
	"context"
)

func LoadMe(ctx context.Context, apiKey string) (Me, error) {
	res, err := loadGETJSON[Response[Me]](ctx, baseURL+"/me", apiKey)
	return res.Data, err
}

func LoadMyShips(ctx context.Context, params PageParams, apiKey string) (Page[Ship], error) {
	return loadParameterized[Page[Ship]](ctx, "/me/ships", params, apiKey)
}
