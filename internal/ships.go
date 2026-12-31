package internal

import (
	"github.com/google/go-querystring/query"
)

func LoadShips(params ShipsParams, apiKey string) (Page[Ship], error) {
	base := baseURL + "/ships?"
	p, err := query.Values(params)
	if err != nil {
		return Page[Ship]{}, err
	}

	u := base + p.Encode()

	return loadGET[Page[Ship]](u, apiKey)
}
