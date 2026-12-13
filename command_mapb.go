package main

import (
	"errors"
	"fmt"
)


func commandMapb(cfg *config) error {
	if cfg.previous == nil {
		return errors.New("you're on the first page")
	}
	
	locationResp, err := cfg.pokeapiClient.ListLocations(cfg.previous)
	if err != nil{
		return err
	}

	for _, result := range locationResp.Results{
		fmt.Println(result.Name)
	}

	cfg.next = locationResp.Next
	cfg.previous = locationResp.Previous

	return nil
}