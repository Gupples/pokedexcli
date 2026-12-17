package main

import (
	"fmt"
	"github.com/Gupples/pokedexcli/internal/api"
)

func commandMapb(cfg *Config) error {
	if cfg.previous == nil {
		fmt.Println("You're on the first page")
		return nil
	}
	data, err := api.GetAPIResults(*cfg.previous)
	if err != nil {
		return err
	}
	areas := data.Areas
	for _, area := range areas {
		fmt.Println(area.Name)
	}
	cfg.previous = cfg.previous
	cfg.next = data.Previous
	return nil
}