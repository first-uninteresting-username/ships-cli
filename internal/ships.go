package internal

func LoadShips(params ShipsParams, apiKey string) (Page[Ship], error) {
	return loadParameterized[Page[Ship]]("/ships", params, apiKey)
}

func LoadShip(ship string, apiKey string) (Ship, error) {
	res, err := loadGETJSON[Response[Ship]](baseURL+"/ships/"+ship, apiKey)
	if err != nil {
		return Ship{}, err
	}

	return res.Data, nil
}

// Check for exists when calling, could not check here because of related
func LoadLookup(params ShipLookupParams, apiKey string) (Lookup, error) {
	res, err := loadParameterized[Response[Lookup]]("/ships/lookup", params, apiKey)
	return res.Data, err
}

// Probably useless for this project
func LoadChanges(params PageParams, apiKey string) (Page[Change], error) {
	return loadParameterized[Page[Change]]("/ships/changes", params, apiKey)
}
