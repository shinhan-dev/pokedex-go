package sharedtypes

import "github.com/shinhan-dev/pokedex-go/internal/pokecache"

type Config struct{
	Next		string
	Previous	string
	Cache		*pokecache.Cache
}
type CliCommand struct{
	Name		string
	Description string
	Callback	func(*Config, ...string) error
}
