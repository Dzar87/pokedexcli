package repl

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Dzar87/pokedexcli/internal/pokeapi"
)

type ReplConfig struct {
	PokeapiClient    pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
	CaughtPokemon    map[string]pokeapi.Pokemon
}

func CleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func StartRepl(cfg *ReplConfig) {
	scanner := bufio.NewScanner(os.Stdin)
	commands := Commands()
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := CleanInput(scanner.Text())
		if len(input) != 0 {
			command, exists := commands[input[0]]
			args := []string{}
			if len(input) > 1 {
				args = input[1:]
			}
			if exists {
				if err := command.Callback(cfg, args...); err != nil {
					fmt.Println(err)
				}
				continue
			} else {
				fmt.Println("Unknown command")
			}
		}
	}
}
