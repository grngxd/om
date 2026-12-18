package main

import (
	"fmt"
	"om/internal/cli"
)

func main() {
	cli.Run()

	database.Set("default-container", "arch")

	value, err := database.Get("default-container")
	if err != nil {
		panic(err)
	}

	fmt.Println(value)
}
