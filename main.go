package main

import (

)

func main() {
	cfg := &config{commands: getCliCommands()}
	startRepl(cfg)
}