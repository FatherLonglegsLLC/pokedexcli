package main

import (
	"github.com/nateex/pokedexcli/internal/pokecache"
	"time"
)

func main() {
	cfg := &config{
		commands: getCommands(),
		cache : pokecache.NewCache(5 * time.Minute),
		caught : make(map[string]pokemon),
	}

	startRepl(cfg)
}
