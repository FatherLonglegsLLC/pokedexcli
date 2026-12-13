package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func commandMap(cfg *config, details ...string) error {
	url := "https://pokeapi.co/api/v2/location-area/"
	
	if cfg.next != nil {
		url = *cfg.next
	}

	var data []byte 

	body, found := cfg.cache.Get(url)
	if found {
		data = body 

	} else {
		response, err := http.Get(url)
		if err != nil {
			return err
		}
		defer response.Body.Close()

		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return fmt.Errorf("bad status: %s", response.Status)
		}

		readed, errTwo := io.ReadAll(response.Body)
		if errTwo != nil {
			return errTwo
		}
		data = readed
	}


	var areas locations
	err := json.Unmarshal(data, &areas)
	if err != nil {
		return err
	}
	cfg.next = areas.Next
	cfg.previous = areas.Previous

	if !found {
		cfg.cache.Add(url, data)

	}

	for _, item := range areas.Results {
		fmt.Println(item.Name)
	}

	return nil

}
