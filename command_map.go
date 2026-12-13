package main

import (
	"fmt"
)

func commandMap(cfg *config) error {
	locationResp, err := cfg.pokeapiClient.ListLocations(cfg.next)
	if err != nil {
		return err
	}

	for _, result := range locationResp.Results {
		fmt.Println(result.Name)
	}

	cfg.next = locationResp.Next
	cfg.previous = locationResp.Previous

	return nil
}
