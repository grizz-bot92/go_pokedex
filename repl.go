package main

import (
	"strings"
	"github.com/grizz-bot92/go_pokedex/internal/pokeapi"
)


func cleanInput(text string)[]string{
	cleanedString := []string{}
	lowered := strings.ToLower(text)
	splitString := strings.Fields(lowered)	
	
	cleanedString = append(cleanedString, splitString...)

	return cleanedString
}

type config struct{
	commands map[string]cliCommand
	next  *string
	previous  *string
	pokeapiClient pokeapi.Client
}

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config)error
}


func getCommands()map[string]cliCommand{
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name: 				"map",
			description:  "Maps next 20 locations ",
			callback: 		commandMap,
		},
		"mapb": {
			name:    			"mapb",
			description:  "Shows previous 20 locations",
			callback: 		commandMapb,  
		},
	}
}

