package internal

import (
	"context"
	"net/url"
)

func (c *Client) LoadPrograms(ctx context.Context) ([]ProgramStats, error) {
	res, err := c.loadGETJSON[Response[[]ProgramStats]](ctx, baseURL+"/programs")
	return res.Data, err
}

func (c *Client) LoadProgram(ctx context.Context, id string) (ProgramDetails, error) {
	res, err := c.loadGETJSON[Response[ProgramDetails]](ctx, baseURL+"/programs/"+url.PathEscape(id))
	return res.Data, err
}

func (c *Client) LoadStats(ctx context.Context) (Stats, error) {
	res, err := c.loadGETJSON[Response[Stats]](ctx, baseURL+"/stats")
	return res.Data, err
}

func (c *Client) LoadTimeseries(ctx context.Context, params TimeseriesParams) ([]Period, error) {
	res, err := c.loadParameterized[Response[[]Period]](ctx, "/stats/timeseries", params)
	return res.Data, err
}

func (c *Client) LoadStatus(ctx context.Context) (Status, error) {
	res, err := c.loadGETJSON[Response[Status]](ctx, baseURL+"/status")
	return res.Data, err
}
