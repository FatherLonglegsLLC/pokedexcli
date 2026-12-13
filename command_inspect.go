package main

import (
	"fmt"
)

func commandInspect(cfg *config, details ...string) error {
	if len(details) == 0 {
		return fmt.Errorf("No Pokemon specified")
	}
	name := details[0]

	pokemon, ok := cfg.caught[name] 
	if !ok {
		return fmt.Errorf("You haven't caught a %s to inspect!", name)
	}

	fmt.Printf("Name: %s\n", name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Printf("Stats:\n")

	for _, s := range pokemon.Stats {
		fmt.Printf("  -%v: %v\n", s.Stat.StatName, s.BaseStat)
	}

	fmt.Printf("Types:\n")

	for _, t := range pokemon.Types {
		fmt.Printf("  - %v\n", t.Type.TypeName)
	}

	return nil 
}
