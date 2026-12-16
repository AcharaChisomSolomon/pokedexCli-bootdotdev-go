package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/AcharaChisomSolomon/pokedexCli-bootdotdev-go/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	cliCommands map[string]cliCommand
	previousURL string
	nextURL     string
	commands    []string
	pokedex     map[string]pokeapi.Pokemon
}

func getCommands() map[string]cliCommand {
	commands := map[string]cliCommand{}

	commands["exit"] = cliCommand{
		name:        "exit",
		description: "Exit the Pokedex",
		callback:    commandExit,
	}
	commands["help"] = cliCommand{
		name:        "help",
		description: "Displays a help message",
		callback:    commandHelp,
	}
	commands["map"] = cliCommand{
		name:        "map",
		description: "display 20 location areas of the Pokemon World at a time",
		callback:    commandMap,
	}
	commands["mapb"] = cliCommand{
		name:        "mapb",
		description: "display 20 previous shown location areas of the Pokemon World",
		callback:    commandMapb,
	}
	commands["explore"] = cliCommand{
		name:        "explore",
		description: "show all pokemons in the given area. Usage: explore <area-name>",
		callback:    commandExplore,
	}
	commands["catch"] = cliCommand{
		name:        "catch",
		description: "attempts to capture a pokemon and adds it to your pokedex. Usage: catch <pokemon-name>",
		callback:    commandCatch,
	}
	commands["inspect"] = cliCommand{
		name:        "inspect",
		description: "shows info about the pokemon if captured. Usage: inspect <pokemon-name>",
		callback:    commandInspect,
	}
	commands["pokedex"] = cliCommand{
		name:        "pokedex",
		description: "displays all pokemon captured during the course of the game",
		callback:    commandPokedex,
	}

	return commands
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")

		sucessfulRead := scanner.Scan()
		if err := scanner.Err(); err != nil || sucessfulRead == false {
			fmt.Println("could not read/parse input")
			return
		}

		input    := scanner.Text()
		commands := cleanInput(input)
		if len(commands) == 0 {
			fmt.Println("no command was entered")
			continue
		}

		cfg.commands = commands
		if command, exists := cfg.cliCommands[commands[0]]; exists {
			if err := command.callback(cfg); err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}

func cleanInput(text string) []string  {
	text    = strings.Trim(text, " ")
	words  := strings.Split(text, " ")

	output := []string{}
	for _, word := range words {
		word = strings.Trim(word, " ")
		if word == "" {
			continue
		}
		output = append(output, strings.ToLower(word))
	}

	return output
}
