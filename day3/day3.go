package main

import (
	"bufio"
	"day3/part2"
	"fmt"
	"os"
)

func main() {

	// Open a file
	file, err := os.Open("./input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	r := bufio.NewReader(file)

	part2.Run(r)
}
