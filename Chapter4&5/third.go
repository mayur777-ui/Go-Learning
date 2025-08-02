package main

import (
	"errors"
	"fmt"
)

func sum(a *int, b *int) int {
	// fmt.Println(*a + *b)
	// c := *a + *b
	return *a + *b
}

func mapTokey(m map[string]int, key string, value int) {
	m[key] = value
	for key, value := range m {
		fmt.Println(key, " : ", value)
	}
}

func fibo(r int) {
	a := 0
	b := 1
	var c int
	for i := 0; i < r; i++ {
		c = a + b
		if a > 7 {
			break
		}
		println(a)
		a = b
		b = c
	}
}

func errorHanling(s *int) error {
	if *s == 3 {
		return errors.New("why you enter 3")
	}
	*s = *s + 6
	return nil
}

func errorHanling1(s *int) {
	if *s == 3 {
		panic("why you enter 3")
	}
	*s += 6
}

func main() {
	a, b := 1, 3
	m := make(map[string]int)

	mapTokey(m, "hello", sum(&a, &b))
	fibo(7)
	value := 3
	err := errorHanling(&value)
	if err != nil {
		fmt.Print(err)
	} else {
		fmt.Print(value)
	}
	errorHanling1(&value)
	fmt.Print(value)

}
