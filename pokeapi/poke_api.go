package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/AcharaChisomSolomon/pokedexCli-bootdotdev-go/pokecache"
)

var cache pokecache.Cache = pokecache.NewCache()

func getLocationAreasFromCache(url string) (LocationAreas, bool) {
	data, exists := cache.Get(url)
	if !exists {
		return LocationAreas{}, false
	}

	var locationAreas LocationAreas
	if err := json.Unmarshal(data, &locationAreas); err != nil {
		return LocationAreas{}, false
	}
	return locationAreas, true
}

func GetLocationAreas(url string) (LocationAreas, error)  {
	if locationAreas, success := getLocationAreasFromCache(url); success {
		fmt.Println("=========================")
		fmt.Println("Read from the Cache")
		fmt.Println("=========================")
		return locationAreas, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return LocationAreas{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreas{}, err
	}
	cache.Add(url, data)

	var locationAreas LocationAreas
	if err := json.Unmarshal(data, &locationAreas); err != nil {
		return LocationAreas{}, err
	}

	fmt.Println("=========================")
	fmt.Println("Read from the WEB")
	fmt.Println("=========================")

	return locationAreas, nil
}
