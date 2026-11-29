package main

import (
	"net/http"
	"io"
	"encoding/json"
	"fmt"
)

func commandMap(cfg *config) error {
	url := "https://pokeapi.co/api/v2/location-area/"
	if cfg.next != nil {
		url = *cfg.next
	}

	response, err := http.Get(url)
	 if err != nil {
		return err 
	 }
	defer response.Body.Close()
	 readed, err := io.ReadAll(response.Body)
	 if err != nil {
		return err
	 } 
	 var areas locations
	 err = json.Unmarshal(readed, &areas)
	 if err != nil {
		return err 
	 }
	 cfg.next = areas.Next
	 cfg.previous = areas.Previous 

	 for _, item := range areas.Results {
		fmt.Println(item.Name)
	 }




	return nil 

}