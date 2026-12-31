package internal

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/go-querystring/query"
)

const NoAPIKey = ""

// AI written start

const maxImageSize = 20 << 20 //nolint:unused // 20 MiB

type Image struct {
	Data        []byte
	ContentType string // "image/png", "image/jpeg", ...
}

// AI written end
// I feel I need to justify myself why I used AI here
// I did so, because I asked it what type image should be, and it output this struct with a few examples how to use it
// I didn't want to fraud, and it was perfectly fine, so I decided to use it

func loadGET(url string, apiKey string) (io.ReadCloser, error) {
	var result io.ReadCloser
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return result, err
	}
	if apiKey != NoAPIKey {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	res, err := client.Do(req)
	if err != nil {
		return result, err
	}

	if res.StatusCode != http.StatusOK {
		var e ErrorResponse
		err := json.NewDecoder(res.Body).Decode(&e)
		defer func() { _ = res.Body.Close() }()
		if err != nil || e.Error.Code == "" {
			return result, fmt.Errorf("GET %s: %s", url, res.Status)
		}

		text := fmt.Sprintf("GET %s: %s: %s (%s)", url, res.Status, e.Error.Message, e.Error.Code)
		if e.Error.Param != nil {
			text += fmt.Sprintf(", parameter: %s", *e.Error.Param)
		}

		return result, errors.New(text)
	}
	return res.Body, nil
}

func loadGETJSON[T any](url string, apiKey string) (T, error) {
	var result T

	body, err := loadGET(url, apiKey)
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

func loadScreenshotFromUrl(url string, apiKey string) (Image, error) { //nolint:unused
	var result Image

	body, err := loadGET(url, apiKey)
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

func loadParameterized[T any](endpoint string, params any, apiKey string) (T, error) {
	var result T
	p, err := query.Values(params)
	if err != nil {
		return result, err
	}

	u := baseURL + endpoint + "?" + p.Encode()

	return loadGETJSON[T](u, apiKey)
}
