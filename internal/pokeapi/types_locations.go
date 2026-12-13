package pokeapi

type LocationAreaRef struct {
	Name string  `json:"name"`
	URL string   `json:"url"`	
}

type LocationArea struct {
	Count int   `json:"count"`
	Next *string  `json:"next"`
	Previous *string  `json:"previous"`
	Results  []LocationAreaRef  `json:"results"`

}