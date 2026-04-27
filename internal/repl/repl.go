package repl

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Dzar87/pokeapicli/internal/pokeapi"
)

type ReplConfig struct {
	PokeapiClient    pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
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
			if exists {
				if err := command.Callback(cfg); err != nil {
					fmt.Println(err)
				}
				continue
			} else {
				fmt.Println("Unknown command")
			}
		}
	}
}
