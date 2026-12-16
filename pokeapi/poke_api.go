package pokeapi

import (
	"encoding/json"
	"fmt"
	// "fmt"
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

	return locationAreas, nil
}

func GetPokemonsInAreaFromCache(area string) (PokemonsInArea, bool) {
	data, exists := cache.Get(area)
	if !exists {
		return PokemonsInArea{}, false
	}
	
	var pokemonsInArea PokemonsInArea
	if err := json.Unmarshal(data, &pokemonsInArea); err != nil {
		return PokemonsInArea{}, false
	}

	return pokemonsInArea, true
}

func GetPokemonsInArea(area string) (PokemonsInArea, error) {
	if pokemonsInArea, exists := GetPokemonsInAreaFromCache(area); exists {
		return  pokemonsInArea, nil
	}
	
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s/", area)
	res, err := http.Get(url)
	if err != nil {
		return  PokemonsInArea{}, nil
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return PokemonsInArea{}, nil
	}
	cache.Add(url, data)

	var pokemonsInArea PokemonsInArea
	if err := json.Unmarshal(data, &pokemonsInArea); err != nil {
		return PokemonsInArea{}, err
	}

	return pokemonsInArea, nil
}

func GetPokemonInfoFromCache(pokemon_name string) (Pokemon, bool) {
	data, exists := cache.Get(pokemon_name)
	if !exists {
		return Pokemon{}, false
	}

	var pokemon Pokemon
	if err := json.Unmarshal(data, &pokemon); err != nil {
		return Pokemon{}, false
	}

	return pokemon, true
}

func GetPokemonInfo(pokemon_name string) (Pokemon, error) {
	if pokemon, exists := GetPokemonInfoFromCache(pokemon_name); exists {
		return pokemon, nil
	}
	
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", pokemon_name)
	res, err := http.Get(url)
	if err != nil {
		return Pokemon{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return Pokemon{}, err
	}
	cache.Add(pokemon_name, data)

	var pokemon Pokemon
	if err := json.Unmarshal(data, &pokemon); err != nil {
		return Pokemon{}, err
	}

	return pokemon, nil
}
