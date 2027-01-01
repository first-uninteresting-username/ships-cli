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

func (c *Client) LoadShips(ctx context.Context, params ShipsParams) (Page[Ship], error) {
	return c.loadParameterized[Page[Ship]](ctx, "/ships", params)
}

func (c *Client) LoadShip(ctx context.Context, ship string) (Ship, error) {
	res, err := c.loadGETJSON[Response[Ship]](ctx, baseURL+"/ships/"+url.PathEscape(ship))

	return res.Data, err
}

// Check for exists when calling, could not check here
func (c *Client) LoadLookup(ctx context.Context, params ShipLookupParams) (Lookup, error) {
	res, err := c.loadParameterized[Response[Lookup]](ctx, "/ships/lookup", params)
	return res.Data, err
}

// Probably useless for this project
func (c *Client) LoadChanges(ctx context.Context, params PageParams) (Page[Change], error) {
	return c.loadParameterized[Page[Change]](ctx, "/ships/changes", params)
}

func (c *Client) LoadScreenshot(ctx context.Context, params ScreenshotParams, id string, index int) (Image, error) {
	p, err := query.Values(params)
	if err != nil {
		return Image{}, err
	}
	return c.loadScreenshotFromURL(ctx, baseURL+"/ships/"+url.PathEscape(id)+"/screenshots/"+strconv.Itoa(index)+"?"+p.Encode())
}

func (c *Client) LoadMentions(ctx context.Context, ship string) ([]Mention, error) {
	mentionsURL := baseURL + "/ships/" + url.PathEscape(ship) + "/mentions"

	for attempt := 0; ; attempt++ {
		res, err := c.loadGETJSON[Response[[]Mention]](ctx, mentionsURL)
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

func (c *Client) LoadAllShips(ctx context.Context) ([]Ship, error) {
	body, err := c.loadGET(ctx, baseURL+"/exports/ships.ndjson.gz")
	if err != nil {
		return []Ship{}, err
	}

	defer func() { _ = body.Close() }()

	return decodeGzipNDJSON[Ship](body)
}
