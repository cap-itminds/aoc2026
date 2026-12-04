package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
)

var example1 string = "o??v???y"
var example2 string = "???"
var example3 string = "??bg?v??"
var example4 string = "??b?????"

var distinct = map[byte]byte{
	'r': 1 << 0,
	'o': 1 << 1,
	'y': 1 << 2,
	'g': 1 << 3,
	'b': 1 << 4,
	'v': 1 << 5,
	'?': 0xFF,
}

func take(arr *[]byte, s []byte, len int) {
	for i, a := range s {

		if i < len {
			(*arr)[i] |= 0xFF // set vals to byte.MAXVALUE on first pass
		}

		v, ok := distinct[a]
		if !ok {
			fmt.Println(a)
		}

		(*arr)[i%len] &= v
	}
}

func fold(line []byte) int {
	buf := make([]byte, len(line))

	for i := range line {
		slice := buf[:i+1]

		take(&slice, line, i+1)

		if !slices.Contains(slice, 0) {
			return i + 1
		}
	}

	return 0

}

func part1() int {
	file, err := os.Open("./input2.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return -1

	}
	defer file.Close()

	r := bufio.NewReader(file)

	count := 0

	for {
		l, _, rerr := r.ReadLine()
		if rerr == io.EOF {
			return count
		}
		if rerr != nil {
			fmt.Println(rerr)
			return -1
		}

		count += fold(l)
	}
}

func part2() int {
	file, err := os.Open("./input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return -1

	}
	defer file.Close()

	r := bufio.NewReader(file)

	buf := []byte{}

	for {

		l, _, rerr := r.ReadLine()

		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			fmt.Println(rerr)
			return -1
		}

		buf = append(buf, l...)

	}

	return fold(buf)
}

func main() {
	fmt.Println(part2())
}
