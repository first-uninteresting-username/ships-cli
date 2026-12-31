package internal

import (
	"context"
	"net/url"
)

func LoadPrograms(ctx context.Context, apiKey string) ([]Program, error) {
	res, err := loadGETJSON[Response[[]Program]](ctx, baseURL+"/programs", apiKey)
	return res.Data, err
}

func LoadProgram(ctx context.Context, id string, apiKey string) (Program, error) {
	res, err := loadGETJSON[Response[Program]](ctx, baseURL+"/programs/"+url.PathEscape(id), apiKey)
	return res.Data, err
}

func LoadStats(ctx context.Context, apiKey string) (Stats, error) {
	res, err := loadGETJSON[Response[Stats]](ctx, baseURL+"/stats", apiKey)
	return res.Data, err
}

func LoadTimeseries(ctx context.Context, params TimeseriesParams, apiKey string) (Period, error) {
	res, err := loadParameterized[Response[Period]](ctx, "/stats/timeseries", params, apiKey)
	return res.Data, err
}

func LoadStatus(ctx context.Context, apiKey string) (Status, error) {
	res, err := loadGETJSON[Response[Status]](ctx, baseURL+"/status", apiKey)
	return res.Data, err
}
