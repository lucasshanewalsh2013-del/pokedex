package main

import (
    "fmt"
    "os"
    "strings"
    "bufio"
    "github.com/LucasWalsh11/pokedex/internal/pokeapi"
    "errors"
    "math/rand"
)

type config struct {
    pokeapiClient    pokeapi.Client
    nextLocationsURL *string
    prevLocationsURL *string
    caughtPokemon map[string]pokeapi.Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

type cmds map[string]cliCommand

var commandMap = cmds{
    "exit": {
        name:        "exit",
        description: "Exit the Pokedex",
        callback:    commandExit,
    },
	"help": {
		name: "help",
		description: "give help",
		callback: helper,
	},
    "map": {
        name:        "map",
        description: "display location areas",
        callback:    commandMapf, // or whatever you name the function
    },
    "mapb": {
        name:        "mapb",
        description: "go back in map",
        callback: commandMapb,
    },
    "explore": {
        name:        "explore",
        description: "find pokemon",
        callback: Pokefinder,
    },
    "catch": {
        name: "catch",
        description: "eat a pokemon",
        callback: pokecatcher,
    },
    "inspect": {
        name: "inspect",
        description: "look at ur pokemon",
        callback: pokelooker,
    },
    "pokedex": {
        name: "pokedex",
        description: "look at all pokemon",
        callback: allpokefinder,
    },
}

func startRepl(cfg *config) { // No args here!
    scanner := bufio.NewScanner(os.Stdin)

    for {
        fmt.Print("Pokedex > ")

        if !scanner.Scan() {
            break
        }

        words := cleanInput(scanner.Text())
        if len(words) == 0 {
            continue
        }

        commandName := words[0]
        args := []string{}
        if len(words) > 1 {
            args = words[1:]
        }

        // We need to find the command in the map
        cmd, ok := commandMap[commandName]
        if !ok {
            fmt.Println("Unknown command")
            continue
        }

        // Now we call it with the args we found!
        if err := cmd.callback(cfg, args...); err != nil {
            fmt.Println(err)
        }
    }
}

func cleanInput(text string) []string {
    result := strings.ToLower(text)
    result2 := strings.TrimSpace(result)
    result3 := strings.Fields(result2)
    return result3
}

func commandExit(cfg *config, str ...string) error {
    fmt.Println("Closing the Pokedex... Goodbye!")
    os.Exit(0)
    return nil
}

func helper(cfg *config, str ...string) error {
    fmt.Println("Welcome to the Pokedex!")
    return nil
}

func commandMapf(cfg *config, str ...string) error {
    locationsResp, err := cfg.pokeapiClient.ListLocations(cfg.nextLocationsURL)
    if err != nil {
        return err
    }

    cfg.nextLocationsURL = locationsResp.Next
    cfg.prevLocationsURL = locationsResp.Previous

    for _, loc := range locationsResp.Results {
        fmt.Println(loc.Name)
    }

    return nil
}

func commandMapb(cfg *config, str ...string) error {
    if cfg.prevLocationsURL == nil {
        fmt.Println("you're on the first page")
        return nil
    }

    locationsResp, err := cfg.pokeapiClient.ListLocations(cfg.prevLocationsURL)
    if err != nil {
        return err
    }

    cfg.nextLocationsURL = locationsResp.Next
    cfg.prevLocationsURL = locationsResp.Previous

    for _, loc := range locationsResp.Results {
        fmt.Println(loc.Name)
    }

    return nil
}

func Pokefinder(cfg *config, str ...string) error {
    if len(str) != 1 {
        return errors.New("you must provide a location name")
    }
    name := str[0]
    location, err := cfg.pokeapiClient.GetLocation(name)
    if err != nil {
        return err
    }
    fmt.Printf("Exploring %s...\n", location.Name)
    fmt.Println("Found Pokemon:")
    for _, encounter := range location.PokemonEncounters {
        fmt.Printf(" - %s\n", encounter.Pokemon.Name)
    } 
    return nil
}

func pokecatcher(cfg *config, args ...string) error {
    if len(args) != 1 {
        return errors.New("wrong length bozo")
    }
    name := args[0]
    fmt.Printf("Throwing a Pokeball at %s...\n", name)
    pokemon, err := cfg.pokeapiClient.GetPokemon(name)
    if err != nil {
        return err
    }
    base := pokemon.BaseExperience
    if base < 1 {
	    base = 1
    }
    roll := rand.Intn(base)
    if roll > 40 {
        fmt.Printf("%s escaped!\n", pokemon.Name)
        return nil
    }
    fmt.Printf("%s was caught!\n", pokemon.Name)
    cfg.caughtPokemon[pokemon.Name] = pokemon
    return nil
}

func pokelooker(cfg *config, args ...string) error {
    if len(args) != 1 {
        return errors.New("wrong length bozo")
    }
    name := args[0]
    fmt.Printf("Checking poke stats for %s\n", name)
    pokemon, exists := cfg.caughtPokemon[name]
    if !exists {
        fmt.Println("you have not caught that pokemon")
        return nil
    }
    fmt.Printf("Name: %s\n", pokemon.Name)
    fmt.Printf("Height: %d\n", pokemon.Height)
    fmt.Printf("Weight: %d\n", pokemon.Weight)
    fmt.Println("Stats:")
    for _, stat := range pokemon.Stats {    
        fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
    }
    fmt.Println("Types:")
    for _, t := range pokemon.Types {
        fmt.Printf("  - %s\n", t.Type.Name)
    }
    return nil
}

func allpokefinder(cfg *config, args ...string) error {
    if len(cfg.caughtPokemon) == 0 {
        return errors.New("no pokemon caught bozo")
    }
    for _, name := range cfg.caughtPokemon {
        fmt.Printf(" - %s\n", name.Name)
    }
    return nil
}