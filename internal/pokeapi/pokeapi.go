package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/shinhan-dev/pokedex-go/internal/pokecache"
)

type mapResponse struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string  `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type locationResponse struct {
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	GameIndex int `json:"game_index"`
	ID        int `json:"id"`
	Location  struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Name  string `json:"name"`
	Names []struct {
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			EncounterDetails []struct {
				Chance          int   `json:"chance"`
				ConditionValues []any `json:"condition_values"`
				MaxLevel        int   `json:"max_level"`
				Method          struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				MinLevel int `json:"min_level"`
			} `json:"encounter_details"`
			MaxChance int `json:"max_chance"`
			Version   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}





// Receive url,
// return response struct

// func GetPokemons(url string, c *pokecache.Cache) {
// 	var response areaResponse

// 	resp, err := http.Get(url)



// }

func GetPokeLocation(url string, c *pokecache.Cache) (locationResponse, error){
	return fetchData[locationResponse](url, c)
}

func GetPokeMaps(url string, c *pokecache.Cache) (mapResponse, error){
	return fetchData[mapResponse](url, c)
}


// Receive url,
// return response struct
func fetchData[T any](url string, c *pokecache.Cache) (T, error) {
	var response T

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