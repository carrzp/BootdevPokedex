package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)
	return words
}

func startRepl() string {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("Pokedex >")

		scanner.Scan()
		text := scanner.Text()

		cleanedText := cleanInput(text)

		fmt.Printf("Your command was: %v\n", cleanedText[0])
	}
}
