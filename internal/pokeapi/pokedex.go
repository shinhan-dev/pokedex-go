package pokeapi

import (
	"fmt"
	"sync"
)

//Pokedex memory
var pokedex = make(map[string]Pokemon)

var mu = sync.Mutex{}

func PrintPokeDex() {
	fmt.Println("Pokedex List:")
	for _, pokemon := range pokedex {
		fmt.Printf(" %v - %v\n", pokemon.ID, pokemon.Name)
	}
}

func AddToPokeDex(p Pokemon) {
	mu.Lock()
	defer mu.Unlock()
	pokedex[p.Name] = p
}