package internal

import (
	"github.com/google/go-querystring/query"
)

func LoadShips(params ShipsParams, apiKey string) (Page[Ship], error) {
	p, err := query.Values(params)
	if err != nil {
		return Page[Ship]{}, err
	}

	u := baseURL + "/ships?" + p.Encode()

	return loadGET[Page[Ship]](u, apiKey)
}

func LoadShip(ship string, apiKey string) (Ship, error) {
	res, err := loadGET[Response[Ship]](baseURL+"/ships/"+ship, apiKey)
	if err != nil {
		return Ship{}, err
	}

	return res.Data, nil
}

// Check for exists when calling, could not check here because of related
func LoadLookup(params ShipLookupParams, apiKey string) (Lookup, error) {
	p, err := query.Values(params)
	if err != nil {
		return Lookup{}, err
	}

	u := baseURL + "/ships/lookup?" + p.Encode()

	res, err := loadGET[Response[Lookup]](u, apiKey)
	return res.Data, err
}

// Probably useless for this project
func LoadChanges(params PageParams, apiKey string) (Page[Change], error) {
	p, err := query.Values(params)
	if err != nil {
		return Page[Change]{}, err
	}

	u := baseURL + "/ships/changes?" + p.Encode()

	return loadGET[Page[Change]](u, apiKey)
}
