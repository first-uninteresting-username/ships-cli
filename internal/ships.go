package internal

import "context"

func LoadShips(ctx context.Context, params ShipsParams, apiKey string) (Page[Ship], error) {
	return loadParameterized[Page[Ship]](ctx, "/ships", params, apiKey)
}

func LoadShip(ctx context.Context, ship string, apiKey string) (Ship, error) {
	res, err := loadGETJSON[Response[Ship]](ctx, baseURL+"/ships/"+ship, apiKey)
	if err != nil {
		return Ship{}, err
	}

	return res.Data, nil
}

// Check for exists when calling, could not check here because of related
func LoadLookup(ctx context.Context, params ShipLookupParams, apiKey string) (Lookup, error) {
	res, err := loadParameterized[Response[Lookup]](ctx, "/ships/lookup", params, apiKey)
	return res.Data, err
}

// Probably useless for this project
func LoadChanges(ctx context.Context, params PageParams, apiKey string) (Page[Change], error) {
	return loadParameterized[Page[Change]](ctx, "/ships/changes", params, apiKey)
}
