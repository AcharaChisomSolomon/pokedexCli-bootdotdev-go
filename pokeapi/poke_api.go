package pokeapi

import (
	"encoding/json"
	"net/http"
)

func GetLocationAreas(url string) (LocationAreas, error)  {
	res, err := http.Get(url)
	if err != nil {
		return LocationAreas{}, err
	}
	defer res.Body.Close()

	var locationAreas LocationAreas
	if err := json.NewDecoder(res.Body).Decode(&locationAreas); err != nil {
		return LocationAreas{}, err
	}

	return locationAreas, nil
}
