package internal

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"time"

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

func LoadScreenshot(ctx context.Context, params ScreenshotParams, id string, index int, apiKey string) (Image, error) {
	p, err := query.Values(params)
	if err != nil {
		return Image{}, err
	}
	return loadScreenshotFromUrl(ctx, baseURL+"/ships/"+url.PathEscape(id)+"/screenshots/"+strconv.Itoa(index)+"?"+p.Encode(), apiKey)
}

func LoadMentions(ctx context.Context, ship string, apiKey string) ([]Mention, error) {
	endpoint := baseURL + "/ships/" + url.PathEscape(ship) + "/mentions"

	for attempt := 0; ; attempt++ {
		res, err := loadGETJSON[Response[[]Mention]](ctx, endpoint, apiKey)
		if err == nil {
			return res.Data, nil
		}

		apiError, ok := errors.AsType[*APIError](err)
		if !ok || apiError.RetryAfter <= 0 || attempt >= maxRetries {
			return []Mention{}, err
		}

		select {
		case <-ctx.Done():
			return []Mention{}, fmt.Errorf("gave up waiting to retry: %w (last error: %w)", ctx.Err(), err)
		case <-time.After(apiError.RetryAfter):
		}
	}
}

func LoadAllShips(ctx context.Context, apiKey string) ([]Ship, error) {
	body, err := loadGET(ctx, baseURL+"/exports/ships.ndjson.gz", apiKey)
	if err != nil {
		return []Ship{}, err
	}

	defer func() { _ = body.Close() }()

	return decodeGzipNDJSON[Ship](body)
}
