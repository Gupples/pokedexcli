package main

func main() {
	cfg := &Config{
		commands: getCliCommands(),
		next:     "https://pokeapi.co/api/v2/location-area/",
		previous: "",
	}
	startRepl(cfg)
}
