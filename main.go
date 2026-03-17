package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/shinhan-dev/pokedex-go/internal/pokecache"
	"github.com/shinhan-dev/pokedex-go/internal/sharedtypes"
)



func main() {


	cliCommands := getCliCommands()

	config := &sharedtypes.Config{};
	config.Cache = pokecache.NewCache(time.Second * 120)

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		params := cleanInput(scanner.Text())
		if len(params) == 0 {
			fmt.Printf("")
			continue
		}

		command := params[0]
		c, ok := cliCommands[command]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		
		c.Callback(config, params...)			
		

		
	}
}


