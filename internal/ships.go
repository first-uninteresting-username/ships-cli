package internal

import (
	"context"
	"net/url"
	"strconv"

	"github.com/google/go-querystring/query"
)

func LoadShips(ctx context.Context, params ShipsParams, apiKey string) (Page[Ship], error) {
	return loadParameterized[Page[Ship]](ctx, "/ships", params, apiKey)
}

func LoadShip(ctx context.Context, ship string, apiKey string) (Ship, error) {
	res, err := loadGETJSON[Response[Ship]](ctx, baseURL+"/ships/"+url.PathEscape(ship), apiKey)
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

func LoadScreenshot(ctx context.Context, params ScreenshotParams, apiKey string, id string, index int) (Image, error) {
	p, err := query.Values(params)
	if err != nil {
		return Image{}, err
	}
	return loadScreenshotFromUrl(ctx, baseURL+"/ships/"+url.PathEscape(id)+"/screenshots/"+strconv.Itoa(index)+"?"+p.Encode(), apiKey)
}
