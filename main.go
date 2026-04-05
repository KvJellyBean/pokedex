package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"

	"github.com/KvJellyBean/pokedex/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, string) error
}

type config struct {
	Next     string
	Previous string
}

var commands map[string]cliCommand

var hasExplored bool
var pokemonInArea map[string]struct{}

var pokedex map[string]pokeapi.CatchResponse

func main() {
	pokedex = make(map[string]pokeapi.CatchResponse)
	pokemonInArea = make(map[string]struct{})
	scanner := bufio.NewScanner(os.Stdin)
	cfg := &config{
		Next:     "https://pokeapi.co/api/v2/location-area?offset=0&limit=20",
		Previous: "",
	}
	paramInput := ""
	hasExplored = false

	commands = map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Show 20 map of Pokémon",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Show 20 previous map of Pokémon",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Explore an area to find Pokémon",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a Pokémon in the area",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a Pokémon in your Pokedex",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Show all Pokémon in your Pokedex",
			callback:    commandPokedex,
		},
	}

	for {
		fmt.Print("Pokedex > ")
		if scanned := scanner.Scan(); !scanned {
			break
		}
		textInput := cleanInput(scanner.Text())
		commandInput := textInput[0]
		if len(commandInput) == 0 {
			continue
		} else if len(textInput) >= 2 {
			paramInput = textInput[1]
		} else if len(textInput) == 1 {
			paramInput = ""
		}

		if theCommand, ok := commands[commandInput]; ok {
			theCommand.callback(cfg, paramInput)
		} else {
			fmt.Println("Unknown command")
		}
	}
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func commandExit(conf *config, unusedParam string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(conf *config, unusedParam string) error {
	fmt.Println("Welcome To Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")

	for _, eachCommand := range commands {
		fmt.Printf("%s: %s\n", eachCommand.name, eachCommand.description)
	}
	return nil
}

func commandMap(conf *config, unusedParam string) error {
	if conf.Next == "" {
		fmt.Println("You're on the last page.")
		return nil
	}

	maps, err := pokeapi.GetMap(conf.Next)
	if err != nil {
		fmt.Println("Error: Failed to retrieving the map")
		fmt.Println("Tip: Please try again after a while")
	}

	conf.Next = maps.Next
	conf.Previous = maps.Previous

	for _, eachMap := range maps.Results {
		fmt.Println(eachMap.Name)
	}
	return nil
}

func commandMapb(conf *config, unusedParam string) error {
	if conf.Previous == "" {
		fmt.Println("You're on the first page.")
		return nil
	}

	maps, err := pokeapi.GetMap(conf.Previous)
	if err != nil {
		fmt.Println("Error: Failed to retrieving the map.")
		fmt.Println("Tip: Please try again after a while.")
	}

	conf.Next = maps.Next
	conf.Previous = maps.Previous

	for _, eachMap := range maps.Results {
		fmt.Println(eachMap.Name)
	}
	return nil
}

func commandExplore(conf *config, area string) error {
	if area == "" {
		fmt.Println("Usage: explore <area_name> (e.g., 'explore bell-tower-1f')")
		return nil
	}

	fmt.Println("Exploring " + area + "...")
	clear(pokemonInArea)

	encounters, err := pokeapi.GetExploreMap(area)
	if err != nil {
		fmt.Println("Error: Area not found.")
		fmt.Println("Tip: Use 'map' to see all area, then 'explore <area_name>'")
		return nil
	}

	fmt.Println("Found Pokemon:")
	hasExplored = true

	for _, encounter := range encounters {
		fmt.Println(" - " + encounter.Pokemon.Name)
		pokemonInArea[encounter.Pokemon.Name] = struct{}{}
	}
	return nil
}

func commandCatch(conf *config, pokemonName string) error {
	if pokemonName == "" {
		fmt.Println("Usage: catch <pokemon_name> (e.g., 'catch pikachu')")
		return nil
	}

	if !hasExplored {
		fmt.Println("Error: You haven't explored any area yet!")
		fmt.Println("Tip: Use 'map' to see locations, then 'explore <area_name>' to find Pokémon.")
		return nil
	}

	if _, ok := pokemonInArea[pokemonName]; !ok {
		fmt.Printf("Error: There is no '%s' in this area.\n", pokemonName)
		fmt.Println("Tip: Use 'explore <area_name>' to see which Pokémon are hiding here!")
		return nil
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	pokemon, err := pokeapi.GetPokemon(pokemonName)
	if err != nil {
		fmt.Printf("%s escaped!\n", pokemonName)
	}

	maxBaseExperience := 608 // Source: google
	successRate := (maxBaseExperience - rand.Intn(maxBaseExperience))

	if successRate >= pokemon.BaseExperience {
		fmt.Printf("%s was caught!\n", pokemonName)
		pokedex[pokemonName] = pokemon
		delete(pokemonInArea, pokemonName)
		fmt.Printf("Tip: You may now inspect it with the 'inspect %s' command.\n", pokemonName)
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}

	return nil
}

func commandInspect(conf *config, pokemonName string) error {
	if _, ok := pokedex[pokemonName]; !ok {
		fmt.Printf("Ops! You haven't caught %s\n", pokemonName)
	}

	pokemonTarget := pokedex[pokemonName]

	fmt.Printf("Name: %s\n", pokemonTarget.Name)
	fmt.Printf("Height: %v\n", pokemonTarget.Height)
	fmt.Printf("Weight: %v\n", pokemonTarget.Weight)

	fmt.Println("Stats:")
	for _, val := range pokemonTarget.Stats {
		statsName := val.StatusDetail.Name
		stats := val.BaseStat
		fmt.Printf("  -%v: %v\n", statsName, stats)
	}

	fmt.Println("Types:")
	for _, val := range pokemonTarget.Types {
		theType := val.TypeDetail.Name
		fmt.Printf("  -%v\n", theType)
	}

	return nil
}

func commandPokedex(conf *config, unusedParam string) error {
	fmt.Println("Your Pokedex:")
	for _, pokemon := range pokedex {
		fmt.Printf("- %s\n", pokemon.Name)
	}
	return nil
}
