package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/shinhan-dev/pokedex-go/internal/pokeapi"
	"github.com/shinhan-dev/pokedex-go/internal/pokecache"
)


type Config struct{
	Next		string
	Previous	string
	Cache		*pokecache.Cache
}
type cliCommand struct{
	Name		string
	Description string
	Callback	func(*Config, ...string) error
}


func getCliCommands() map[string]cliCommand {
	cliCommands := map[string]cliCommand{
		"exit": {
			Name:			"exit",
			Description: 	"Exit the Pokedex",
			Callback:		commandExit,	
		},
		"help": {
			Name:			"help",
			Description: 	"Displays a help message",
			Callback:		displayHelp,	
		},
		"map": {
			Name:			"map",
			Description: 	"Displays the names of 20 location area",
			Callback:		displayLocations,	
		},
		"mapb": {
			Name:			"mapb",
			Description: 	"Displays the names of previous 20 location area",
			Callback:		displayPrevLocations,	
		},
		"explore": {
			Name:			"explore",
			Description: 	"explore <area_name>. Explores the area and find pokemons",
			Callback:		exploreArea,	
		},
		"test": {
			Name: "test",
			Description: "test",
			Callback: test,
		},

	}
	return cliCommands
}

func test(c *Config, p ...string) error {
	fmt.Println("===== Currrent Cache =====")
	c.Cache.PrintCache()
	

	return nil

}

func exploreArea(c *Config, p ...string) error {
	if len(p) == 0 {
		fmt.Println("Please add area name. e.g. explore canalave-city-area")
		return nil
	}
	
	return nil
}

func displayLocations(c *Config, p ...string) error{
	//Default Url
	url := "https://pokeapi.co/api/v2/location-area/?limit=20"

	if c.Next != "" {
		url = c.Next
	}

	res, err := pokeapi.GetPokeMaps(url, c.Cache)
	if err != nil {
		fmt.Errorf("[Error] fail to get response: %w\n", err)
		return err
	}

	for _, item := range res.Results {
		fmt.Println(item.Name)
	}

	c.Next = res.Next
	c.Previous = res.Previous

	return nil
}

func displayPrevLocations(c *Config, p ...string) error {
	url := c.Previous
	if url == "" {
		fmt.Println("No more place to go back. You are on the first page of the map.")
		return nil
	}
	res, err := pokeapi.GetPokeMaps(url, c.Cache)
	if err != nil {
		fmt.Errorf("[Error] fail to get response: %w\n", err)
		return err
	}

	for _, item := range res.Results {
		fmt.Println(item.Name)
	}

	c.Next = res.Next
	c.Previous = res.Previous
	return nil

}


func displayHelp(c *Config, p ...string) error {
	fmt.Printf(`
Welcome to the Pokedex!
Usage:

`)
	cliCommands := getCliCommands()
	for _, c := range cliCommands {
		fmt.Printf("%s: %s\n", c.Name, c.Description)
	}
	
	fmt.Println("")

	return nil
}




func cleanInput(text string) []string {
	result := strings.Fields(strings.ToLower(text))
	return result
}

func commandExit(c *Config, p ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}