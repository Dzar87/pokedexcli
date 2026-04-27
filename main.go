package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/Dzar87/pokedexcli/internal/repl"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	commands := repl.Commands()
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := repl.CleanInput(scanner.Text())
		if len(input) != 0 {
			command, exists := commands[input[0]]
			if exists {
				command.Callback()
			}
		}
	}
}
