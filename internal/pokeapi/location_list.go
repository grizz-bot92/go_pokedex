package pokeapi

import(
	"encoding/json"
	"io"
	"net/http"
	"fmt"
)


func (c *Client) ListLocations(pageURL *string) (LocationArea, error) {
	locations := baseUrl + "/location-area"
	if pageURL != nil {
		locations = *pageURL
	}

	req, err := http.NewRequest("GET", locations, nil)
	if err != nil {
		return LocationArea{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return LocationArea{}, err
	}

	if resp.StatusCode != http.StatusOK {
		return LocationArea{}, fmt.Errorf("bad status: %d", resp.StatusCode)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return LocationArea{}, err
	}

	var locationArea LocationArea
	if err := json.Unmarshal(body, &locationArea); err != nil {
		return LocationArea{}, err
	}

	return locationArea, nil
}