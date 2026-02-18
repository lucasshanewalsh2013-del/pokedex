package main

import (
    "bufio"
    "fmt"
    "os"
    "strings"
    "github.com/LucasWalsh11/pokedex/internal/pokeapi"
    "time"
)


func main() {
    cfg := &config{
    pokeapiClient: pokeapi.NewClient(5*time.Second),
    caughtPokemon: make(map[string]pokeapi.Pokemon),
    }
    startRepl(cfg)
    scanner := bufio.NewScanner(os.Stdin)
    for {
        fmt.Print("Pokedex > ")
        scanner.Scan()
        text := scanner.Text()
        cleaned := cleanInput(text)
        if len(cleaned) == 0 {
            continue
        }

        first := cleaned[0]
        first = strings.ToLower(first)

        cmd, ok := commandMap[first]
        if !ok {
            fmt.Println("Unknown command")
            continue
        }

        if err := cmd.callback(cfg); err != nil {
            fmt.Println(err)
        }
    }
}
