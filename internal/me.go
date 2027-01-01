package internal

import (
	"context"
)

func (c *Client) LoadMe(ctx context.Context) (Me, error) {
	res, err := c.loadGETJSON[Response[Me]](ctx, baseURL+"/me")
	return res.Data, err
}

func (c *Client) LoadMyShips(ctx context.Context, params PageParams) (Page[Ship], error) {
	return c.loadParameterized[Page[Ship]](ctx, "/me/ships", params)
}
