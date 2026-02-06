package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/j-machuca/pokedexcli/internal/pokeapi"
)

type config struct {
	pokeapiClient    pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
	caughtPokemon    map[string]pokeapi.Pokemon
}

func startRepl(config *config) {
	scanner := bufio.NewScanner(os.Stdin)
	// Welcome message
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}
		commandName := words[0]
		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}
		command, ok := getCommands()[commandName]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		err := command.callback(config, args...)
		if err != nil {
			fmt.Printf("Error executing command: %v\n", err)
		}
	}
}

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	output = strings.TrimSpace(output)
	words := strings.Fields(output)
	return words
}

type cliCommand struct {
	name        string
	description string
	callback    func(config *config, args ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"pokedex": {
			name:        "pokedex",
			description: "pokedex",
			callback:    commandPokedex,
		},
		"inspect": {
			name:        "inspect",
			description: "inspect <pokemon_name>",
			callback:    commandInspect,
		},
		"explore": {
			name:        "explore",
			description: "explore <location_name>",
			callback:    commandExplore,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the list of areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous list of areas",
			callback:    commandMapb,
		},
		"catch": {
			name:        "catch",
			description: "catch <pokemon_name>",
			callback:    commandCatch,
		},
	}
}
