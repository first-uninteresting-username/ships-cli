package internal

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/go-querystring/query"
)

const NoAPIKey = ""

func loadGET[T any](url string, apikey string) (T, error) {
	var result T
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return result, err
	}
	if apikey != NoAPIKey {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apikey))
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	res, err := client.Do(req)
	if err != nil {
		return result, err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		var e ErrorResponse
		err := json.NewDecoder(res.Body).Decode(&e)
		if err != nil || e.Error.Code == "" {
			return result, fmt.Errorf("GET %s: %s", url, res.Status)
		}

		text := fmt.Sprintf("GET %s: %s: %s (%s)", url, res.Status, e.Error.Message, e.Error.Code)
		if e.Error.Param != nil {
			text += fmt.Sprintf(", parameter: %s", *e.Error.Param)
		}
		return result, errors.New(text)
	}

	err = json.NewDecoder(res.Body).Decode(&result)
	if err != nil {
		return result, err
	}

	return result, nil
}

func loadParameterized[T any](endpoint string, params any, apiKey string) (T, error) {
	var result T
	p, err := query.Values(params)
	if err != nil {
		return result, err
	}

	u := baseURL + endpoint + "?" + p.Encode()

	return loadGET[T](u, apiKey)
}
