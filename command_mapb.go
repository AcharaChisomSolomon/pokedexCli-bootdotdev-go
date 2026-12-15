package main

import (
	"fmt"

	"github.com/AcharaChisomSolomon/pokedexCli-bootdotdev-go/pokeapi"
)

func commandMapb(cfg *config) error {
	if cfg.previousURL == "" {
		fmt.Println("you're on the first page")
		cfg.nextURL = "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20"
		return nil
	}

	locationAreas, err := pokeapi.GetLocationAreas(cfg.previousURL)
	if err != nil {
		fmt.Println("Could not fetch location areas")
		return err
	}

	for _, locationArea := range locationAreas.Results {
		fmt.Printf("%s\n", locationArea.Name)
	}

	if locationAreas.Previous == nil {
		cfg.previousURL = ""
	} else {
		previousURL, ok := locationAreas.Previous.(string)
		if !ok {
			return fmt.Errorf("invalid previous location areas URL")
		}
		cfg.previousURL = previousURL
	}
	cfg.nextURL = locationAreas.Next

	return nil
}
