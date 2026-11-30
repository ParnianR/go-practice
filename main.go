package main

import (

	"fmt"
	"unicode"
)
	
func getName() (string, bool) {
	
	var name string
	valid := true

	fmt.Println("Who are you?")
	fmt.Scanln(&name)

	for _, characters := range name {
		if !unicode.IsLetter (characters) {
		valid = false
	}
	}

	if !valid {
		fmt.Println("Invalid")
	}

	return name, valid

	
}

func welcomeUser(name string){

	switch name {
	case "Peter", "peter":
		fmt.Println("Hello Peter! Your task is to develop the Go application.")

	case "Sara", "sara":
		fmt.Println("Welcome Sara! We are happy to have you in our team.")

	case "Nia", "nia":
		fmt.Println("Hey Nia! Welcome back! Let's get started.")

	case "Jack", "jack":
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