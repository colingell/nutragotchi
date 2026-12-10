package main

import (
	"fmt"
	"os"
)

func main() {
	var name string
	fmt.Print("Enter your name: ")
	if _, err := fmt.Scanln(&name); err != nil {
		fmt.Fprintln(os.Stderr, "Could not read your name:", err)
		os.Exit(1)
	}
	fmt.Printf("Hello %s!\n", name)
}
