package repl

import (
	"errors"
	"fmt"
	"os"
)

type cliCommand struct {
	name        string
	description string
	Callback    func(*ReplConfig, ...string) error
}

func Commands() map[string]cliCommand {
	return map[string]cliCommand{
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
