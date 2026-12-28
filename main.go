package main

func main() {
	cfg := config{
		commands: getCommands(),
		pokedex:  pokedexData{},
	}
	startRepl(&cfg)
}
