package main

import(
	"encoding/json"
	"io"
	"fmt"
	"net/http"
)


func commandMapb(c *config) error {
	if c.previous == nil{
		fmt.Println("you're on the first page")
		return nil
	}

	locations := *c.previous

	resp, err := http.Get(locations)

	if err != nil{
		return err
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil{
		return err
	}

	var locationArea LocationArea
	if err := json.Unmarshal(body, &locationArea); err != nil{
		return err
	}

	for _, result := range locationArea.Results{
		fmt.Println(result.Name)
	}

	c.next = locationArea.Next
	c.previous = locationArea.Previous

	return nil
}