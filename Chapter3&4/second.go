package main

import "fmt"

func main() {
	// Todo arrays
	// fmt.Print("hello arr")
	// var arr = [...]string{"hello", "mayur"}

	// for i := 0; i < len(arr); i++ {
	// 	fmt.Print(arr[i])
	// 	fmt.Print(" ")
	// }

	arr := [...][2]int{
		{1, 2},
		{3, 4},
		{5, 6},
	}
	for i := 0; i < len(arr); i++ {
		for j := 0; j < len(arr[i]); j++ {
			fmt.Print(arr[i][j])
			fmt.Print(" ")
		}
		fmt.Println() // new line after each row
	}
	fmt.Print(arr)

	// todo slice
	slice := make([]string, 3)
	newslice := append(slice, "hello", "hy", "how")
	fmt.Print(slice)
	fmt.Print(newslice)
	slice1 = make([]string, 0, 3)
	newslice1 := append(slice, "hello", "hy", "how")
	fmt.Print(slice1)
	fmt.Print(newslice1)

	// Todo map

	m := make(map[string]int)

	// Insert
	m["go"] = 100
	m["python"] = 80

	// Update
	m["python"] = 90

	// Read
	fmt.Println(m["go"])
	fmt.Println(m["java"])

	// Check existence
	val, ok := m["python"]
	if ok {
		fmt.Println("Python:", val)
	}

	// Delete
	delete(m, "python")

	// Loop
	for key, value := range m {
		fmt.Println(key, value)
	}

	var useInput string

	fmt.Scanln(&useInput)

	var newString string
	for i := len(useInput) - 1; i >= 0; i-- {
		newString += string(useInput[i])
	}
	if newString == useInput {
		fmt.Print("yes it is a  palindrom")
	} else {
		fmt.Print("no it's not")
	}

}
