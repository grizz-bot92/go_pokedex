package main

import (
	"github.com/grizz-bot92/go_pokedex/internal/pokeapi"

	"time"
)

func main(){
	pokeClient := pokeapi.NewClient(5 * time.Second)
	cfg := &config{
		commands:  getCommands(),
		pokeapiClient: pokeClient,
	}

	startRepl(cfg)
}

