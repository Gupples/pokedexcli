package main

import (
	"strings"
	"os"
	"bufio"
	"fmt"
)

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
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleanInput := cleanInput(input)
		command := cleanInput[0]
		fmt.Printf("Your command was: %s\n", command)
	}
}