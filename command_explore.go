package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func commandExplore(cfg *config, details ...string) error {
	if len(details) == 0 {
		return fmt.Errorf("No location provided")
	}
	name := details[0]
	fmt.Printf("Exploring %s...\n", name,)

	url := "https://pokeapi.co/api/v2/location-area/" + name 
	
	var holder []byte 
	var ok bool 

	holder, ok = cfg.cache.Get(url)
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

	var pokemen names 
	err3 := json.Unmarshal(holder, &pokemen)
	if err3 != nil {
		return err3
	}

	fmt.Printf("Found Pokemon:\n")

	for _, item := range pokemen.Encounters {
		fmt.Printf(" - %s\n", item.Pokemon.Name)
	}
	return nil 
}
