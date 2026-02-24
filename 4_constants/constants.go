package main

import "fmt"

const age = 30

func main() {
	//const name = "golang"
	//name="javascript"

	const (
		port = 5000
		host = "localhost"
	)

	fmt.Println(port, host)
}
