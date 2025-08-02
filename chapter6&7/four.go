package main

import "fmt"

type hello struct {
	name string
	age  age
}

func (h hello) display() {
	fmt.Println(h.name, h.age)
}

func (h *hello) changeDetails() {
	h.name = "Khushi"
	h.age = 17
}

// Todo type Declaration
type age int

func (a age) check() bool {
	return a > 18 && a < 21
}

type Speaker interface {
	Speak()
}

type Dog struct{}
type Cat struct{}

func (d Dog) Speak() {
	fmt.Println("Woof!")
}

func (d Cat) Speak() {
	fmt.Println("meow!")
}

func Print[T any](s []T) {
	for _, i := range s {
		fmt.Print(i)
	}
}
func main() {
	userDetail := hello{
		name: "mayur",
		age:  20,
	}
	userDetail.display()
	userDetail.changeDetails()
	userDetail.display()
	fmt.Print(userDetail.age.check())

	arr := []Speaker{Dog{}, Cat{}}
	for _, a := range arr {
		a.Speak()
	}

	bodyTypes := []string{"sedan", "suv", "Convertable", "hatchback"}
	fmt.Print(bodyTypes)
	idxToRem := 2
	bodyTypes = append(bodyTypes[:idxToRem], bodyTypes[idxToRem+1:]...)
	fmt.Print(bodyTypes[idxToRem+1:])
}
