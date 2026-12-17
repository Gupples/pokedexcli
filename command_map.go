package main

import (
	"fmt"
	"github.com/Gupples/pokedexcli/internal/api"
)

func commandMap(cfg *Config) error {
	if cfg.next == nil {
		fmt.Println("You're on the last page")
		return nil
	}
	data, err := api.GetAPIResults(*cfg.next)
	if err != nil {
		return err
	}
	areas := data.Areas
	for _, area := range areas {
		fmt.Println(area.Name)
	}
	cfg.previous = data.Previous
	cfg.next = data.Next
	return nil
}