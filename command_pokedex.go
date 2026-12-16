package main

import "fmt"

func commandPokedex(cfg *config) error {
	if len(cfg.pokedex) == 0 {
		fmt.Println("Your Pokedex is empty...")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for name := range cfg.pokedex {
		fmt.Printf(" - %v\n", name)
	}
	return nil
}
