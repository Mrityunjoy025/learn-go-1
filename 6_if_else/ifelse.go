package main

import "fmt"

func main() {

	if age := 15; age >= 18 {
		fmt.Println("person is an adult", age)
	} else if age >= 12 {
		fmt.Println("person is a teenager", age)
	}
}
