package main

import (
	"time"

	"github.com/Dzar87/pokedexcli/internal/pokeapi"
	"github.com/Dzar87/pokedexcli/internal/repl"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, 5*time.Minute)
	cfg := &repl.ReplConfig{
		PokeapiClient: pokeClient,
		CaughtPokemon: make(map[string]pokeapi.Pokemon),
	}
	repl.StartRepl(cfg)
}
