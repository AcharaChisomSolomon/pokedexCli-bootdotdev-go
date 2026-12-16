package main

import (
	"errors"
	"fmt"

	"github.com/AcharaChisomSolomon/pokedexCli-bootdotdev-go/pokeapi"
)


func commandExplore(cfg *config) error {
	if len(cfg.commands) < 2 {
		return errors.New("<area-name> not given")
	}

	area := cfg.commands[1]
	pokemonsInArea, err := pokeapi.GetPokemonsInArea(area)
	if err != nil {
		return fmt.Errorf("could not get info about '%s'", area)
	}

	fmt.Printf("Exploring %s...\n", area)

	if len(pokemonsInArea.PokemonEncounters) == 0 {
		fmt.Println("No Pokemons found.")
	} else {
		fmt.Println("Found Pokemon:")
	}

	for _, pokemon := range pokemonsInArea.PokemonEncounters {
		fmt.Printf(" - %s\n", pokemon.Pokemon.Name)
	}
	return nil
}
