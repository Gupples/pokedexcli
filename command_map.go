package main

import (
	"fmt"
	"io"
	"net/http"
)

func commandMap(cfg *config) error {
	res, err := http.Get("https://pokeapi.co/api/v2/location-area/")
	if err != nil {
		return err
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode > 299 {
		return fmt.Errorf("Response failed with status code: %v and\nbody: %s\n", res.StatusCode, body)
	}
	fmt.Printf("%s", body)
	return nil
}