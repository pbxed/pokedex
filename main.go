package main

import (
	"bufio"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/pbxed/pokedexcli/internal/cache"
	"github.com/pbxed/pokedexcli/internal/client"
)

type cliCommand struct {
	name        string
	description string
	callback    func(c *config, param string) error
}

type config struct {
	Next     string
	Previous *string
}

type Pokemon struct {
	Name   string
	Height int
	Weight int
	Stats  Stats
	Types  []string
}

type Stats struct {
	Hp             int
	Attack         int
	Defense        int
	SpecialAttack  int
	SpecialDefense int
	Speed          int
}

var supportedCommands map[string]cliCommand
var locationAreaCache *cache.Cache
var caughtPokemon map[string]Pokemon

func main() {
	config := config{Next: "", Previous: nil}
	locationAreaCache = cache.NewCache(time.Duration(1 * time.Minute))

	supportedCommands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Lists location-areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "map back",
			description: "Lists location-areas",
			callback:    commandMapBack,
		},
		"explore": {
			name:        "explore",
			description: "Explores a location and lists pokemon encountered",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempt to catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect caught pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Check your pokedex",
			callback:    commandPokedex,
		},
	}

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Welcome to the Pokedex!")

	for {
		fmt.Printf("Pokedex > ")
		scanner.Scan()
		userInput := scanner.Text()

		tokens := cleanInput(userInput)
		if len(tokens) == 0 {
			continue
		}

		command := tokens[0]

		if value, exists := supportedCommands[command]; exists {
			switch command {
			case "explore":
				value.callback(&config, tokens[1])
			case "catch":
				value.callback(&config, tokens[1])
			case "inspect":
				value.callback(&config, tokens[1])
			default:
				value.callback(&config, "")
			}
		} else {
			fmt.Printf("Unknown command")
		}
	}
}

func cleanInput(text string) []string {
	result := strings.Fields(text)

	for i, word := range result {
		result[i] = strings.ToLower(word)
	}

	return result
}

func commandExit(c *config, param string) error {
	fmt.Printf("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config, param string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")

	for _, cmd := range supportedCommands {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}

	return nil
}

func commandMap(c *config, param string) error {
	baseURL := "https://pokeapi.co/api/v2/location-area"
	fullURL := baseURL
	if c.Next != "" {
		fullURL += "?" + c.Next
	}

	var result []client.LocationArea
	var next string
	var prev *string
	var err error

	if cachedData, ok := locationAreaCache.Get(fullURL); ok {
		result, next, prev, err = client.ParseLocationResponse(cachedData)

		if err != nil {
			return fmt.Errorf("error parsing cached data: %v", err)
		}
	} else {
		var responseBytes []byte
		result, next, prev, responseBytes, err = client.GetLocations(baseURL, c.Next)

		if err != nil {
			return fmt.Errorf("error retrieving location areas: %v", err)
		}

		locationAreaCache.Add(fullURL, responseBytes)
	}

	nextQueryParam, err := url.Parse(next)
	if err != nil {
		return fmt.Errorf("error retrieving query params: %v", err)
	}

	c.Next = nextQueryParam.RawQuery

	if prev == nil {
		c.Previous = nil
	} else {
		prevQueryParam, err := url.Parse(*prev)

		if err != nil {
			return fmt.Errorf("error retrieving query params: %v", err)
		}

		prevStr := prevQueryParam.RawQuery
		c.Previous = &prevStr
	}

	for _, locationAreaName := range result {
		fmt.Println(locationAreaName.Name)
	}

	return nil
}

func commandMapBack(c *config, param string) error {
	if c.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	baseURL := "https://pokeapi.co/api/v2/location-area"
	fullURL := baseURL + "?" + *c.Previous

	var result []client.LocationArea
	var next string
	var prev *string
	var err error

	if cachedData, ok := locationAreaCache.Get(fullURL); ok {
		result, next, prev, err = client.ParseLocationResponse(cachedData)
		if err != nil {
			log.Fatalf("error parsing cached data: %v", err)
		}
	} else {
		var responseBytes []byte

		result, next, prev, responseBytes, err = client.GetLocations(baseURL, *c.Previous)
		if err != nil {
			log.Fatalf("error retrieving query params: %v", err)
		}

		locationAreaCache.Add(fullURL, responseBytes)
	}

	nextQueryParam, err := url.Parse(next)
	if err != nil {
		log.Fatalf("error retrieving query params: %v", err)
	}
	c.Next = nextQueryParam.RawQuery

	if prev == nil {
		c.Previous = nil
	} else {
		prevQueryParam, err := url.Parse(*prev)
		if err != nil {
			log.Fatalf("error retrieving query params")
		}
		prevStr := prevQueryParam.RawQuery
		c.Previous = &prevStr

	}

	for _, locationAreaName := range result {
		fmt.Println(locationAreaName.Name)
	}

	return nil
}

func commandExplore(c *config, location string) error {
	fmt.Printf("Exploring %s\n", location)
	baseURL := "https://pokeapi.co/api/v2/location-area"

	httpClient := &http.Client{
		Timeout: 10 * time.Second,
	}

	var result []client.Pokemon
	var err error

	if cachedData, ok := locationAreaCache.Get(baseURL + "/" + location); ok {
		result, err = client.ParseLocationAreaDetailsResponse(cachedData)

		if err != nil {
			return fmt.Errorf("error parsing cached data: %v", err)
		}
	} else {
		var responseBytes []byte
		result, responseBytes, err = client.GetPokemonByLocation(httpClient, baseURL, location)

		if err != nil {
			log.Fatalf("error getting pokemon by location: %v", err)
		}

		locationAreaCache.Add(baseURL+"/"+location, responseBytes)
	}

	for _, pokemon := range result {
		fmt.Println(pokemon.Name)
	}

	return nil
}

func commandCatch(c *config, pokemon string) error {
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)

	if caughtPokemon == nil {
		caughtPokemon = make(map[string]Pokemon)
	}

	httpClient := &http.Client{
		Timeout: 10 * time.Second,
	}
	baseURL := "https://pokeapi.co/api/v2/pokemon"

	chanceCatch := rand.IntN(1000)

	pokemonDetails, _, err := client.GetPokemonDetails(httpClient, baseURL, pokemon)
	if err != nil {
		return fmt.Errorf("error getting base experience by pokemon: %v", err)
	}

	if chanceCatch > pokemonDetails.BaseExperience {
		fmt.Printf("%s was caught!\n", pokemon)

		pokemonStats := Stats{}

		for _, stat := range pokemonDetails.Stats {
			switch stat.Stat.Name {
			case "hp":
				pokemonStats.Hp = stat.BaseStat
			case "attack":
				pokemonStats.Attack = stat.BaseStat
			case "defense":
				pokemonStats.Defense = stat.BaseStat
			case "special-attack":
				pokemonStats.SpecialAttack = stat.BaseStat
			case "special-defense":
				pokemonStats.SpecialDefense = stat.BaseStat
			case "speed":
				pokemonStats.Speed = stat.BaseStat
			default:
				continue
			}
		}

		pokemonTypes := []string{}

		for _, t := range pokemonDetails.Types {
			pokemonTypes = append(pokemonTypes, t.Type.Name)
		}

		pokedexInput := Pokemon{
			Name:   pokemonDetails.Name,
			Height: pokemonDetails.Height,
			Weight: pokemonDetails.Weight,
			Stats:  pokemonStats,
			Types:  pokemonTypes,
		}

		caughtPokemon[pokemonDetails.Name] = pokedexInput
	} else {
		fmt.Printf("%s escaped!\n", pokemon)
	}

	return nil
}

func commandInspect(c *config, pokemon string) error {
	if value, exists := caughtPokemon[pokemon]; exists {
		fmt.Printf("Name: %s\nHeight: %d\nWeight: %d\nStats:\n", value.Name, value.Height, value.Weight)
		fmt.Printf("  -hp: %d\n", value.Stats.Hp)
		fmt.Printf("  -attack: %d\n", value.Stats.Attack)
		fmt.Printf("  -defense: %d\n", value.Stats.Defense)
		fmt.Printf("  -special-attack: %d\n", value.Stats.SpecialAttack)
		fmt.Printf("  -special-defense: %d\n", value.Stats.SpecialDefense)
		fmt.Printf("  -speed: %d\n", value.Stats.Speed)
		fmt.Printf("Types:\n")
		for _, t := range value.Types {
			fmt.Printf("  - %s\n", t)
		}
	} else {
		fmt.Printf("you have not caught that pokemon\n")
	}

	return nil
}

func commandPokedex(c *config, param string) error {
	fmt.Println("Your pokedex:")
	for _, v := range caughtPokemon {
		fmt.Printf(". - %s\n", v.Name)
	}

	return nil
}
