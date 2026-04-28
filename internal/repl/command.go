package repl

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	Callback    func(*ReplConfig, ...string) error
}

func Commands() map[string]cliCommand {
	return map[string]cliCommand{
		"pokedex": {
			name:        "pokedex",
			description: "List your Pokémon",
			Callback:    commandPokedex,
		},
		"inspect": {
			name:        "inspect <pokemon_name>",
			description: "View details about a caught Pokémon",
			Callback:    commandInspect,
		},
		"catch": {
			name:        "catch <pokemon_name>",
			description: "Catch a Pokémon",
			Callback:    commandCatch,
		},
		"explore": {
			name:        "explore <location_name>",
			description: "Explore a location",
			Callback:    commandExplore,
		},
		"map": {
			name:        "map",
			description: "Get the next page of locations",
			Callback:    commandMapForward,
		},
		"mapb": {
			name:        "mapb",
			description: "Get the previous page of locations",
			Callback:    commandMapBack,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			Callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Display a help message",
			Callback:    commandHelp,
		},
	}
}

func commandExit(cfg *ReplConfig, args ...string) error {
	defer os.Exit(0)
	fmt.Println("Closing the Pokedex... Goodbye!")
	return nil
}

func commandHelp(cfg *ReplConfig, args ...string) error {
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n")
	for _, cmd := range Commands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

func commandMapForward(cfg *ReplConfig, args ...string) error {
	locationsResponse, err := cfg.PokeapiClient.ListLocations(cfg.nextLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = locationsResponse.Next
	cfg.prevLocationsURL = locationsResponse.Previous

	for _, locationArea := range locationsResponse.Results {
		fmt.Println(locationArea.Name)
	}
	return nil
}
func commandMapBack(cfg *ReplConfig, args ...string) error {
	if cfg.prevLocationsURL == nil {
		return errors.New("you're on the first page")
	}
	locationsResponse, err := cfg.PokeapiClient.ListLocations(cfg.prevLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = locationsResponse.Next
	cfg.prevLocationsURL = locationsResponse.Previous

	for _, locationArea := range locationsResponse.Results {
		fmt.Println(locationArea.Name)
	}
	return nil
}

func commandExplore(cfg *ReplConfig, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a location name")
	}
	name := args[0]
	location, err := cfg.PokeapiClient.GetLocation(name)
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %s...\n", name)
	if len(location.PokemonEncounters) == 0 {
		fmt.Println("No Pokemon")
		return nil
	}
	fmt.Println("Found Pokemon:")
	for _, encounter := range location.PokemonEncounters {
		fmt.Printf("- %s\n", encounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *ReplConfig, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}
	name := strings.ToLower(args[0])
	pokemon, err := cfg.PokeapiClient.GetPokemon(name)
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", name)
	if rand.Intn(pokemon.BaseExperience) > 40 {
		fmt.Printf("%s escaped!\n", name)
		return nil
	}
	fmt.Printf("%s was caught!\n", name)
	cfg.CaughtPokemon[pokemon.Name] = pokemon
	return nil
}

func commandInspect(cfg *ReplConfig, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	name := strings.ToLower(args[0])
	pokemon, ok := cfg.CaughtPokemon[name]
	if !ok {
		fmt.Println("you have not caught that pokemon")
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("-%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, _type := range pokemon.Types {
		fmt.Printf("- %s\n", _type.Type.Name)
	}

	return nil
}

func commandPokedex(cfg *ReplConfig, args ...string) error {
	fmt.Println("Your Pokedex:")
	for k, _ := range cfg.CaughtPokemon {
		fmt.Println(" -", k)
	}
	return nil
}
