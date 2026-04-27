package main

import (
	"time"

	"github.com/Dzar87/pokedexcli/internal/pokeapi"
	"github.com/Dzar87/pokedexcli/internal/repl"
)

func main() {
	pokeClient := pokeapi.NewClient(5 * time.Second)
	cfg := &repl.ReplConfig{
		PokeapiClient: pokeClient,
	}
	repl.StartRepl(cfg)
}
