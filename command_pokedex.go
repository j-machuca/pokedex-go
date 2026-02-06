package main

import (
	"errors"
	"fmt"
)

func commandPokedex(config *config, args ...string) error {
	if len(args) != 0 {
		return errors.New("pokedex does not take any arguments")
	}
	if len(config.caughtPokemon) == 0 {
		fmt.Println("Your Pokedex is empty! Go catch some Pokemon!")
		return nil
	}
	fmt.Println("Your Pokedex: ")
	for _, pokemon := range config.caughtPokemon {
		fmt.Printf(" - %s \n", pokemon.Name)
	}
	return nil
}
