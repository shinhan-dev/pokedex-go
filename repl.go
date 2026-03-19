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
		"catch": {
			Name: "catch",
			Description: "catch <pokemon_name>. Catch the pokemon.",
			Callback: catch,
		},
		"inspect": {
			Name: "inspect",
			Description: "inspect <pokemon_name>. Inspect the pokemon.",
			Callback: inspect,
		},
		"pokedex": {
			Name: "pokedex",
			Description: "Display the list of pokemons in Pokedex.",
			Callback: displayPokedex,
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

func displayPokedex(c *config, p ...string) error {
	pokeapi.PrintPokeDex()
	return nil
}



func inspect(c *config, p ...string) error {
	ok := checkParameter(p, paramStrings{
		noparam: " - Usage: inspect <pokemon-name> e.g. inspect pikachu",
		toomany: " - It takes only one pokemon name.",
	})
	if !ok {
		return nil
	}
	pokeapi.PrintInspectPokemon(p[1])
	return nil
}


func catch(c *config, p ...string) error {
	ok := checkParameter(p, paramStrings{
		noparam: " - Usage: catch <pokemon-name> e.g. catch pikachu",
		toomany: " - It takes only one pokemon name.",
	})
	if !ok {
		return nil
	}

	pokemon := p[1]

	fmt.Printf("Throwing a Pokeball at %v...\n", pokemon)
	ok, err := pokeapi.CatchPokemon(c, pokemon)
	if err != nil {
		fmt.Errorf("[Error] Something went wrong")
		return err
	}
	switch ok{
	case false:
		fmt.Printf("%v escaped!\n", pokemon)
	case true:
		fmt.Printf("%v was caught!\n", pokemon)

	}
	return nil
}

func exploreArea(c *config, p ...string) error {
	ok := checkParameter(p, paramStrings{
		noparam: " - Usage: explore <area-name> e.g. explore canalave-city-area",
		toomany: " - It takes only one area name.",
	})
	if !ok {
		return nil
	}
	fmt.Println("Exploring pastoria-city-area...")
	first_param := p[1] 
	pokemons, err := pokeapi.GetPokemons(c, first_param)
	if err != nil {
		fmt.Errorf("[Error] fail to get pokemons: %w", err)
		return err
	}
	fmt.Println("Found Pokemon:")
	for _, v := range pokemons {
		fmt.Printf(" - %s\n", v.Name)
	}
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

type paramStrings struct{
	noparam	string
	toomany	string
}
func checkParameter(p []string, s paramStrings) bool{

	if len(p) == 1 {
		fmt.Println(s.noparam)
		return false
	}
	if len(p) > 2 {
		fmt.Println(s.toomany)
		return false
	}

	return true
}
