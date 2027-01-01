package internal

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/google/go-querystring/query"
)

const NoAPIKey = ""

const maxRetries = 5

// AI written start

const maxImageSize = 20 << 20 // 20 MiB

type Image struct {
	Data        []byte
	ContentType string // "image/png", "image/jpeg", ...
}

// AI written end
// I feel I need to justify myself why I used AI here
// I did so, because I asked it what type image should be, and it output this struct with a few examples how to use it
// I didn't want to fraud, and it was perfectly fine, so I decided to use it

type APIError struct {
	StatusCode int
	URL        string
	Code       ErrorCode
	Message    string
	Param      *string
	RetryAfter time.Duration // 0 if the server didn't send it
}

type Client struct {
	apiKey string
	http   *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		http:   &http.Client{},
	}
}

// loadGET returns the body of a successful response. The caller must close it.
// Cancelling ctx also stops reading the body, so keep it alive until then.
func (c *Client) loadGET(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if c.apiKey != NoAPIKey {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))
	}

	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		defer func() { _ = res.Body.Close() }()
		return nil, responseError(url, res)
	}
	return res.Body, nil
}

func (e *APIError) Error() string {
	// AI written start
	text := fmt.Sprintf("GET %s: %d %s", e.URL, e.StatusCode, http.StatusText(e.StatusCode))
	if e.Code == "" {
		return text
	}
	// AI written end

	text += fmt.Sprintf(": %s (%s)", e.Message, e.Code)
	if e.Param != nil {
		text += fmt.Sprintf(", parameter: %s", *e.Param)
	}
	return text
}

func responseError(url string, res *http.Response) error {
	var e ErrorResponse
	_ = json.NewDecoder(res.Body).Decode(&e)

	retryAfter, err := strconv.Atoi(res.Header.Get("Retry-After"))
	if err != nil {
		retryAfter = 0
	}

	return &APIError{
		StatusCode: res.StatusCode,
		URL:        url,
		Code:       e.Error.Code,
		Message:    e.Error.Message,
		Param:      e.Error.Param,
		RetryAfter: time.Duration(retryAfter) * time.Second,
	}
}

func (c *Client) loadGETJSON[T any](ctx context.Context, url string) (T, error) {
	var result T

	body, err := c.loadGET(ctx, url)
	if err != nil {
		return result, err
	}

	defer func() { _ = body.Close() }()
	err = json.NewDecoder(body).Decode(&result)
	if err != nil {
		return result, err
	}

	return result, nil
}

func (c *Client) loadScreenshotFromURL(ctx context.Context, url string) (Image, error) {
	var result Image

	body, err := c.loadGET(ctx, url)
	if err != nil {
		return result, err
	}

	defer func() { _ = body.Close() }()
	// AI written start

	// Read one byte past the limit so oversized images fail instead of being truncated.
	data, err := io.ReadAll(io.LimitReader(body, maxImageSize+1))

	if err != nil {
		return result, fmt.Errorf("read image: %w", err)
	}
	if len(data) > maxImageSize {
		return result, fmt.Errorf("image exceeds %d bytes", maxImageSize)
	}

	// AI written end
	// Part of those examples mentioned in Image AI written block

	return Image{Data: data, ContentType: http.DetectContentType(data)}, nil
}

func (c *Client) loadParameterized[T any](ctx context.Context, endpoint string, params any) (T, error) {
	var result T
	p, err := query.Values(params)
	if err != nil {
		return result, err
	}

	u := baseURL + endpoint + "?" + p.Encode()

	return c.loadGETJSON[T](ctx, u)
}

func decodeGzipNDJSON[T any](r io.Reader) ([]T, error) {
	zr, err := gzip.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("open gzip: %w", err)
	}
	defer func() { _ = zr.Close() }()

	var items []T
	dec := json.NewDecoder(zr)
	for {
		var v T
		err := dec.Decode(&v)
		if errors.Is(err, io.EOF) {
			return items, nil
		}
		if err != nil {
			return []T{}, fmt.Errorf("decode: %w", err)
		}
		items = append(items, v)
	}
}
