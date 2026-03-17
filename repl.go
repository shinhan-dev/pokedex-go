package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/shinhan-dev/pokedex-go/internal/pokeapi"
	"github.com/shinhan-dev/pokedex-go/internal/sharedtypes"
)

type cliCommand = sharedtypes.CliCommand
type config = sharedtypes.Config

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
			Callback:		displayNextLocations,	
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

func test(c *config, p ...string) error {
	fmt.Println("===== Currrent Cache =====")
	c.Cache.PrintCache()
	

	return nil

}

func exploreArea(c *config, p ...string) error {
	if len(p) == 1 {
		fmt.Println("Please add area name. e.g. explore canalave-city-area")
		return nil
	}
	if len(p) > 2 {
		fmt.Println("Please use only one word. e.g. explore canalave-city-area")
		return nil
		
	}

	url := "https://pokeapi.co/api/v2/location-area/" + p[1]

	fmt.Println(url)
	

	
	return nil
}

func displayNextLocations(c *config, p ...string) error{

	results, err := pokeapi.GetNextMap(c)
	if err != nil {
		fmt.Errorf("[Error] fail to get the map: %w\n", err)
		return err
	}

	for _, item := range results {
		fmt.Println(item.Name)
	}

	return nil
}

func displayPrevLocations(c *config, p ...string) error {
	results, err := pokeapi.GetPreviousMap(c)
	if err != nil {
		fmt.Errorf("[Error] fail to get the map: %w\n", err)
		return err
	}

	for _, item := range results {
		fmt.Println(item.Name)
	}
	
	return nil
}


func displayHelp(c *config, p ...string) error {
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

func commandExit(c *config, p ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}