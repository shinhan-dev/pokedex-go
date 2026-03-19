package pokeapi

import (
	"fmt"
	"sync"
)

//Pokedex memory
var pokedex = make(map[string]Pokemon)

var mu = sync.Mutex{}

func PrintPokeDex() {
	mu.Lock()
	defer mu.Unlock()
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

func PrintInspectPokemon(s string) {
	mu.Lock()
	defer mu.Unlock()

	p, ok := pokedex[s]
	if !ok {
		fmt.Printf("%v is not in Pokedex\n", s)
	}

	fmt.Printf(
`Name: %v
Height: %v
Weight: %v
`, 
		p.Name, 
		p.Height, 
		p.Weight)

	fmt.Println("Stats:")
	for _, v := range p.Stats {
		fmt.Printf("  -%v: %v\n", v.Stat.Name, v.BaseStat)

	}
	fmt.Println("Types:")
	for _, v := range p.Types {
		fmt.Printf("  -%v\n", v.Type.Name)
	}
	
	







}