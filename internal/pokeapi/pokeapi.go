package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"

	"github.com/shinhan-dev/pokedex-go/internal/pokecache"
	"github.com/shinhan-dev/pokedex-go/internal/sharedtypes"
)

type mapResponse struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string  `json:"previous"`
	Results  mapResult `json:"results"`
}
type mapResult []struct {
	Name string `json:"name"`
	URL  string `json:"url"`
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
	} `json:"pokemon_encounters"`
}

type Pokemon struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Order         int    `json:"order"`
	BaseExperience int `json:"base_experience"`
	Height    int `json:"height"`
	Weight int `json:"weight"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
	IsDefault              bool   `json:"is_default"`
	LocationAreaEncounters string `json:"location_area_encounters"`
}

type pokemonResult []struct{
	Name string `json:"name"`
	URL  string `json:"url"`
}


type config = sharedtypes.Config
type cache = pokecache.Cache


func CatchPokemon(c *config, p string) (catch bool, err error) {
	pokemon, err := getPokemon(c,p)
	if err != nil {
		fmt.Errorf("[Error] %v", err)
		return false, err
	}
	
	const maxRoll = 500
	variance := rand.IntN(150) + 100
	difficulty := pokemon.BaseExperience + variance
	playerRoll := rand.IntN(maxRoll)

	if playerRoll >= difficulty || playerRoll > 480 {
		catch = true
		AddToPokeDex(pokemon)
	}

	return catch, nil
}


func getPokemon(c *config, p string) (Pokemon, error) {

	url := "https://pokeapi.co/api/v2/pokemon/" + p

	res, err := fetchData[Pokemon](url, c.Cache)
	if err != nil {
		fmt.Errorf("[Error] %v", err)
		return res , err
	}


	return res, nil

}


func GetPokemons(c *config, path string) (pokemonResult, error) {

	result := pokemonResult{}


	if path == "" {
		return nil, nil
	}
	url := "https://pokeapi.co/api/v2/location-area/" + path
	res, err :=	fetchData[locationResponse](url, c.Cache)
	if err != nil {
		fmt.Errorf("[Error] fail to get pokemons: %v", err)
		return nil, err
	}

	for _, v := range res.PokemonEncounters {
		result = append(result, v.Pokemon)
	}

	return result, nil

}

func GetNextMap(c *config) (mapResult, error){
	url := "https://pokeapi.co/api/v2/location-area/?limit=20"
	if c.Next != "" {
		url = c.Next
	}

	res, err := fetchData[mapResponse](url, c.Cache)
	if err != nil {
		fmt.Errorf("[Error] fail to fetch data: %w\n", err)
		return nil, err
	}

	c.Next = res.Next
	c.Previous = res.Previous

	return res.Results, nil
}

func GetPreviousMap(c *config) (mapResult, error){
	url := c.Previous
	if url == "" {
		fmt.Println("No more place to go back. You are on the first page of the map.")
		return nil, nil
	}

	res, err := fetchData[mapResponse](url, c.Cache)
	if err != nil {
		return nil, err
	}
	c.Next = res.Next
	c.Previous = res.Previous

	return res.Results, nil
}



// Receive url,
// return response struct
func fetchData[T any](url string, c *cache) (T, error) {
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