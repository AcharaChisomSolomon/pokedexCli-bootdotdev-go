package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config) error
}

type config struct {
	cliCommands map[string]cliCommand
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
			fmt.Println("no comand was entered")
			continue
		}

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
