package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/Dzar87/pokedexcli/internal/repl"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		output := repl.CleanInput(input)
		fmt.Printf("Your command was: %s\n", output[0])
	}
}
