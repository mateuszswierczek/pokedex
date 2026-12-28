package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	commands map[string]cliCommand
	pokedex  pokedexData
}

type pokedexData struct {
	Count    int       `json:"count"`
	Results  []results `json:"results"`
	Next     string    `json:"next"`
	Previous string    `json:"previous"`
}

type results struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

func (p *pokedexData) print_results() {
	for _, result := range p.Results {
		fmt.Println(result.Name)
	}
}

func cleanInput(text string) []string {
	//FIXME
	var r []string
	// foo := strings.ToLower(text)
	for _, t := range strings.Fields(text) {
		r = append(r, strings.ToLower(string(t)))
	}
	return r
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	commands := getCommands()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")
	for command := range commands {
		fmt.Println(commands[command].name, ": ", commands[command].description)
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleaned := cleanInput(input)
		if len(cleaned) <= 0 {
			continue
		}
		command_word := cleaned[0]
		command, exists := cfg.commands[command_word]
		if exists {
			err := command.callback(cfg)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
			continue
		}

	}
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays the help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Fetch 20 locations",
			callback:    fetch_data,
		},
		"mapb": {
			name:        "mapb",
			description: "Fetch -20 locations",
			callback:    fetch_data_back,
		},
	}
}

func fetch_data_back(cfg *config) error {
	url := ""
	if cfg.pokedex.Previous == "" {
		fmt.Println("No data to get backwards")
		return nil
	} else {
		url = cfg.pokedex.Previous
	}

	req, err := http.NewRequest("GET", url, nil)

	if err != nil {
		fmt.Println("Error fetching")
		return nil
	}
	res, err := http.DefaultClient.Do(req)

	if err != nil {
		fmt.Println("Error fetching")
		return nil
	}

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)

	if err != nil {
		fmt.Print("Error reading request body")
		return nil
	}
	v := pokedexData{}
	err = json.Unmarshal(body, &v)
	if err != nil {
		fmt.Println("Couldn't unmarshal")
		return nil
	}
	cfg.pokedex = v
	v.print_results()
	return nil
}

func fetch_data(cfg *config) error {
	url := ""
	if cfg.pokedex.Next == "" {
		url = "https://pokeapi.co/api/v2/location-area/"
	} else {
		url = cfg.pokedex.Next
	}

	req, err := http.NewRequest("GET", url, nil)

	if err != nil {
		fmt.Println("Error fetching")
		return nil
	}
	res, err := http.DefaultClient.Do(req)

	if err != nil {
		fmt.Println("Error fetching")
		return nil
	}

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)

	if err != nil {
		fmt.Print("Error reading request body")
		return nil
	}
	v := pokedexData{}
	err = json.Unmarshal(body, &v)
	if err != nil {
		fmt.Println("Couldn't unmarshal")
		return nil
	}
	cfg.pokedex = v
	v.print_results()
	return nil
}
