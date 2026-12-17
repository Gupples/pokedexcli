package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	commands map[string]cliCommand
	next     *string
	previous *string
}

type cliCommand struct {
	name        string
	description string
	callback    func(*Config) error
}

func getCliCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Explain how to use the Pokedex",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Display the next page of location area endpoints",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display the previous page of location area endpoints",
			callback:    commandMapb,
		},
	}
}

func cleanInput(text string) []string {
	if text == "" {
		return []string{}
	}
	result := strings.Split(text, " ")
	for i, word := range result {
		result[i] = strings.ToLower(word)
	}

	return result
}

func startRepl(cfg *Config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleanInput := cleanInput(input)
		if len(cleanInput) == 0 {
			continue
		}
		command := cleanInput[0]
		registeredCommand, ok := cfg.commands[command]
		if ok {
			err := registeredCommand.callback(cfg)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
