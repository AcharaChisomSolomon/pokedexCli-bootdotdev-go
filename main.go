package main

import "github.com/AcharaChisomSolomon/pokedexCli-bootdotdev-go/pokeapi"

func main() {
	cfg := config{
		cliCommands: getCommands(),
		pokedex:     map[string]pokeapi.Pokemon{},
		nextURL:     "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20",
	}

	startRepl(&cfg)
}
