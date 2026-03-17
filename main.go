package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/shinhan-dev/pokedex-go/internal/pokecache"
)



func main() {


	cliCommands := getCliCommands()

	config := &Config{};
	config.Cache = pokecache.NewCache(time.Second * 120)

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			fmt.Printf("")
			continue
		}

		command := words[0]
		c, ok := cliCommands[command]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		

		c.Callback(config)			
		

		
	}
}


