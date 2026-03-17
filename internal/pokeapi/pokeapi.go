package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/shinhan-dev/pokedex-go/internal/pokecache"
)

type response struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string  `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}


// Receive url,
// return response struct

func GetPokeLocations(url string, c *pokecache.Cache) (response, error) {
	var response response

	cachedBytes, ok := c.Get(url)
	if ok {
		err := json.Unmarshal(cachedBytes, &response)
		if err != nil {
			return response, err
		}
		return response, nil
	}
	
	resp, err := http.Get(url)
	if err != nil {
		fmt.Errorf("[Error] fail to get response: %w", err)
		return response, err
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return response, err
	}
	
	// Store Cache
	c.Add(url, bodyBytes)

	err = json.Unmarshal(bodyBytes, &response)
	if err != nil {
		return response, err
	}


	
	return response, nil
}