package main

import (
	"fmt"
)

func commandPokedex(cfg *config, details ...string) error {

	if len(cfg.caught) == 0 {
		return fmt.Errorf("You don't have any Pokemon")
	}

	for _, s := range cfg.caught {
		fmt.Printf("  - %v\n", s.Name)
	}

	return nil 
	
}
