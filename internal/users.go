package internal

import (
	"context"
	"net/url"
)

func LoadUser(ctx context.Context, slackID string, apiKey string) (User, error) {
	res, err := loadGETJSON[Response[User]](ctx, baseURL+"/users/"+url.PathEscape(slackID), apiKey)
	return res.Data, err
}

func LoadUserByGitHub(ctx context.Context, params UserLookupParams, apiKey string) (User, error) {
	res, err := loadParameterized[Response[User]](ctx, "/users/lookup", params, apiKey)
	return res.Data, err
}

func LoadUserShipsBySlackID(ctx context.Context, params PageParams, slackID string, apiKey string) (Page[Ship], error) {
	return loadParameterized[Page[Ship]](ctx, "/users/"+url.PathEscape(slackID)+"/ships", params, apiKey)
}
