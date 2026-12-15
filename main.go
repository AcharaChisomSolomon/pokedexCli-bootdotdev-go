package main

func main() {
	cfg := config{
		cliCommands: getCommands(),
		nextURL:     "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20",
	}

	startRepl(&cfg)
}
