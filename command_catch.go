package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"math/rand"
)

func commandCatch(cfg *config, details ...string) error {
	if len(details) == 0 {
		return fmt.Errorf("No pokemon specified")
	}
	name := details[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	url := "https://pokeapi.co/api/v2/pokemon/" + name 

	holder, ok := cfg.cache.Get(url)
	if !ok {
		res, err := http.Get(url)
		if err != nil {
			return err 
		}
		defer res.Body.Close()
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return fmt.Errorf("bad status: %s", res.Status)
		}
		readed, errTwo := io.ReadAll(res.Body)
		if errTwo != nil {
			return errTwo
		}
		holder = readed 
		cfg.cache.Add(url, holder)
	}

	var target pokemon 
	err3 := json.Unmarshal(holder, &target)
	if err3 != nil {
		return err3
	}

	if target.BaseXP >= 300 {
		fmt.Printf("%s is beyond your skills\n", name)
	}

	//fmt.Printf("Throwing a ball at %s\n", name)
	roll := rand.Intn(300) + 1
	if roll > target.BaseXP {
		cfg.caught[name] = target
		fmt.Printf("%s was caught!\n", name)
	} else {
		fmt.Printf("%s escaped!\n", name)
	}

	return nil
}
