package main

func main() {
	baseURL := "https://pokeapi.co/api/v2/location-area/"
	cfg := &Config{
		commands: getCliCommands(),
		next: &baseURL,
	}
	startRepl(cfg)
}
