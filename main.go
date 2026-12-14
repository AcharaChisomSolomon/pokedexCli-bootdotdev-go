package main

func main() {
	cfg := config{
		cliCommands: getCommands(),
	}

	startRepl(&cfg)
}
