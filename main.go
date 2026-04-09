package main

import (
	"log"
	"os"
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	// result := Hex(string(data))
	result := Bin(string(data))

	os.WriteFile("output.txt", []byte(result), 0644)
}
