package main

import (
	"errors"
	"fmt"
	"math/rand"

	"github.com/AcharaChisomSolomon/pokedexCli-bootdotdev-go/pokeapi"
)

func commandCatch(cfg *config) error {
	if len(cfg.commands) < 2 {
		return errors.New("<pokemon-name> not given")
	}

	pokemon_name := cfg.commands[1]
	if _, exists := cfg.pokedex[pokemon_name]; exists {
		fmt.Printf("'%s' is already in Pokedex!\n", pokemon_name)
		return nil
	}

	pokemon, err := pokeapi.GetPokemonInfo(pokemon_name)
	if err != nil {
		return fmt.Errorf("could not find info on '%s'", pokemon_name)
	}

	score := getPokemonCaptureScore(pokemon.BaseExperience)
	is_captured := rand.Float64() <= score

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon_name)
	if is_captured {
		fmt.Printf("%s was caught!\n", pokemon_name)
		cfg.pokedex[pokemon_name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemon_name)
	}

	return nil
}

func getPokemonCaptureScore(exp int) float64 {
	exp = exp % 300;
	return 1.0 - (float64(exp) / 300.0)
}