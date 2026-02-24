package main

import "fmt"

// func printSlice[T int | string | bool](items []T) {
// 	for _, item := range items {
// 		fmt.Println(item)
// 	}
// }

// func printStringSlice(items []string) {
// 	for _, item := range items {
// 		fmt.Println(item)
// 	}
// }

type stack[T any] struct {
	elements []T
}

func main() {
	myStack := stack[string]{
		elements: []string{"golang"},
	}

	fmt.Println(myStack)

}
