package internal

import (
	"context"
	"net/url"
)

func (c *Client) LoadUser(ctx context.Context, slackID string) (User, error) {
	res, err := c.loadGETJSON[Response[User]](ctx, baseURL+"/users/"+url.PathEscape(slackID))
	return res.Data, err
}

func (c *Client) LoadUserByGitHub(ctx context.Context, params UserLookupParams) (User, error) {
	res, err := c.loadParameterized[Response[User]](ctx, "/users/lookup", params)
	return res.Data, err
}

func (c *Client) LoadUserShipsBySlackID(ctx context.Context, params PageParams, slackID string) (Page[Ship], error) {
	return c.loadParameterized[Page[Ship]](ctx, "/users/"+url.PathEscape(slackID)+"/ships", params)
}
