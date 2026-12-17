package main

import (
	"fmt"
	"github.com/Gupples/pokedexcli/internal/api"
)

func commandMap(cfg *Config) error {
	data, err := api.GetAPIResults(cfg.next)
	if err != nil {
		return err
	}
	areas := data.Areas
	for _, area := range areas {
		fmt.Println(area.Name)
	}
	cfg.previous = cfg.next
	cfg.next = *data.Next
	return nil
}