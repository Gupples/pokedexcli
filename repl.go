package main

import (
	"strings"
	"os"
	"bufio"
	"fmt"
)

type cliCommand struct {
	name		string
	description	string
	callback	func() error
}


func cleanInput(text string) []string {
	if text == "" {
		return []string {}
	}
	result := strings.Split(text, " ")
	for i, word := range result {
		result[i] = strings.ToLower(word)
	}

	return result
}

func startRepl() {
	commands := map[string]cliCommand{
		"exit": {
			name:		 "exit",
			description: "Exit the Pokedex",
			callback: 	 commandExit,
		},
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleanInput := cleanInput(input)
		command := cleanInput[0]
		
	}
}