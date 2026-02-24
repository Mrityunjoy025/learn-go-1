package main

import (
	"fmt"
	"maps"
)

func main() {
	// // creating map
	// m := make(map[string]string)

	// //setting an element
	// m["name"] = "golang"
	// m["area"] = "backend"

	// //get an element
	// fmt.Println(m["name"], m["area"])

	// m := make(map[string]int)
	// m["age"] = 30
	// m["price"] = 50

	// fmt.Println(m["age"])
	// fmt.Println(m)
	// delete(m, "price")
	// fmt.Println(m)

	// clear(m)
	// fmt.Println(m)

	m1 := map[string]int{"price": 40, "phones": 3}
	m2 := map[string]int{"price": 40, "phones": 3}
	fmt.Println(m1)
	fmt.Println(m2)
	fmt.Println(maps.Equal(m1, m2))

	// v, ok := m["price"]
	// fmt.Println(v)

	// if ok {
	// 	fmt.Println("all ok")
	// } else {
	// 	fmt.Println("not ok")
	// }
}
