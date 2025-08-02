package main

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"time"
)

func main() {
	fmt.Println("Hello, World!")
	var name string = "mayur"
	fmt.Println(name)
	name = "1"
	fmt.Println(name)
	number := 12
	fmt.Println(name, number)

	//todo Working with strings
	str1 := "working with go"
	str2 := "so you are learning go"
	str3 := str1 + ", " + str2
	fmt.Println(strings.Index(str3, "so you are learning go"))
	fmt.Println(str3[:17])
	fmt.Println(strings.Replace(str3, "working", "learning", 1), strings.Replace(str3, "learning", "working", 1))
	fmt.Println(strings.ToUpper(str3))
	fmt.Println(strings.Contains(str3, "go"))

	//! Note: Strings in Go are immutable. This means that operations like strings.Replace(name, "some", "any") do not modify the original string variable 'name'. Instead, they return a new string with the changes, leaving the original string unchanged.

	// todo floats
	tempC := 32.0
	tempf := tempC*9/5 + 32
	fmt.Println(tempf)

	// todo
	num := 23
	println(math.Pow(float64(num), 3))
	println(int64(math.Pow(3, 2)))
	println(int64(math.Sqrt(float64(16))))

	// ! user input
	fmt.Print("enter you name: ")
	var name1 string
	fmt.Scanln(&name1)
	// todo pointers
	var stringPtr *string
	stringr := "hello"
	stringPtr = &stringr
	fmt.Print(&stringPtr)

	// todo conditional in go

	var isTrue bool = true
	if isTrue {
		fmt.Print("yes it's true")
	} else {
		fmt.Print("no it's false")
	}

	// todo loop in go

	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}
	i := 1
	for {
		fmt.Print("hello")
		if i == 1 {
			break
		}
	}

	// rock-paper-scissor
	var userInput string
	fmt.Println("enter you move: ")

	for i := 0; i < 3; i++ {
		rand.Seed(time.Now().UnixNano())
		computerChooseNum := rand.Intn(3)
		var compChoice string
		switch computerChooseNum {
		case 0:
			compChoice = "Rock"
		case 1:
			compChoice = "Paper"
		case 2:
			compChoice = "Sissor"
		}

		fmt.Scanln(&userInput)

		switch {
		case userInput == compChoice:
			fmt.Println("its a tie")
		case (userInput == "Rock" && compChoice != "Paper") || (userInput == "Paper" && compChoice != "Sissor") || (userInput == "Sissor" && compChoice != "Rock"):
			fmt.Println("ohh you win this round bro")
		default:
			fmt.Println("computer win this round with", compChoice)
		}

	}
}
