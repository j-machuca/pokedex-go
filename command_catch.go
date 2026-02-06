package main

import (
	"fmt"
	"math/rand"
)

func commandCatch(config *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("you must provide a pokemon name")
	}
	name := args[0]
	pokemon, err := config.pokeapiClient.GetPokemon(name)
	if err != nil {
		return err
	}
	res := rand.Intn(pokemon.BaseExperience)
	fmt.Printf("Throwing a Pokeball at %s... \n", pokemon.Name)
	if res > 40 {
		fmt.Printf("%s escaped! \n", pokemon.Name)
	}
	fmt.Printf("%s was caught!\n", pokemon.Name)
	config.caughtPokemon[pokemon.Name] = pokemon
	return nil
}
