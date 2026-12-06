package main

import (
	"fmt"
)

func commandHelp() error {

	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage: \n\n")

	for command, fields := range getCommands() {
		fmt.Printf("%v: %v\n", command, fields.description)
	}
	return nil
}
