package main

import (
	"fmt"
	"strings"
	"unicode"
)

func getName() (string, bool) {

	var name string
	valid := true

	fmt.Println("Who are you?")
	fmt.Scanln(&name)

	for _, characters := range name {
		if !unicode.IsLetter(characters) {
			valid = false
		}
	}

	if !valid {
		fmt.Println("Invalid")
	}

	return name, valid

}

func welcomeUser(name string) {

	switch strings.ToLower(name) {
	case "peter":
		fmt.Println("Hello Peter! Your task is to develop the Go application.")

	case "sara":
		fmt.Println("Welcome Sara! We are happy to have you in our team.")

	case "nia":
		fmt.Println("Hey Nia! Welcome back! Let's get started.")

	case "jack":
		fmt.Println("Hi Jack! Your task is to review the project.")

	default:
		fmt.Println("Sorry, I don't know you!")
	}

}

func main() {

	name, valid := getName()

	if valid {
		welcomeUser(name)
	}

}
