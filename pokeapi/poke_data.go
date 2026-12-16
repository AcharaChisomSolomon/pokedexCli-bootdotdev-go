package pokeapi

type LocationArea struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type LocationAreas struct {
	Next     string         `json:"next"`
	Previous any            `json:"previous"`
	Results  []LocationArea `json:"results"`
}

type PokemonMini struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type PokemonsInArea struct {
	PokemonEncounters []struct {
		Pokemon PokemonMini `json:"pokemon"`
	} `json:"pokemon_encounters"`
}
