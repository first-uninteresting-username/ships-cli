package internal

import "context"

func (c *Client) LoadFines(ctx context.Context, params FinesParams) (Page[Fine], error) {
	return c.loadParameterized[Page[Fine]](ctx, "/fines", params)
}
