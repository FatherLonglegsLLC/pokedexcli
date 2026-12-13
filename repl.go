package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"github.com/nateex/pokedexcli/internal/pokecache"
)

type config struct {
	commands map[string]cliCommand
	next     *string
	previous *string
	cache *pokecache.Cache
	caught map[string]pokemon 
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Shows next 20 map locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Shows previous 20 map locations",
			callback:    commandMapb,
		},
		"explore": {
			name:		"explore",
			description: "Display the names of all Pokemon found in area",
			callback:	commandExplore,
		},
		"catch": {
			name:		"catch",
			description: "Catch a Pokemon",
			callback:	commandCatch,
		},
		"inspect": {
			name:		"inspect",
			description: "See a Pokemon's stats",
			callback: 	commandInspect,
		},
		"pokedex": {
			name:		"pokedex",
			description: "List your pokemon",
			callback:	commandPokedex,
		},
	}
}

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)
	return words
}

func startRepl(cfg *config) {

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text := scanner.Text()
		words := cleanInput(text)
		if len(words) == 0 {
			continue
		}
		input := words[0]
		command, exists := cfg.commands[input]
		if !exists {
			fmt.Println("Unknown command")
			continue
		}
		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}

		err := command.callback(cfg, args...)
		if err != nil {
			fmt.Println(err)
		}
	}
}
