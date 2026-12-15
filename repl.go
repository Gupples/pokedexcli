package main

import (
	"strings"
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