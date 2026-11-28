package main

import (
	"strings"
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
}

type cliCommand struct {
	name        string
	description string
	callback    func(c *config)error
}

type Results struct {
	Name string  `json:"name"`
	Url string   `json:"url"`	
}

type LocationArea struct {
	Count int   `json:"count"`
	Next *string  `json:"next"`
	Previous *string  `json:"previous"`
	Results  []Results  `json:"results"`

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

