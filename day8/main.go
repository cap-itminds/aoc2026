package main

import (
	"fmt"
	"math"
)

type passPassword struct {
	seed          string
	start, length int
}

var (
	input = passPassword{
		seed:   "gncqthjs",
		start:  1391,
		length: 16,
	}

	input2 = passPassword{
		seed:   "gncqthjs",
		start:  1391 + 100000000000000,
		length: 16,
	}

	example = passPassword{
		seed:   "abcde",
		start:  60,
		length: 8,
	}
)

func f(seedLen, i int64) int64 {
	x := i

	if i < seedLen {
		return i
	}

	iter := seedLen + 2

	for x > seedLen {
		_iter := math.Sqrt(float64(x-seedLen) * 2)
		iter = int64(math.Round(_iter))

		if iter < 0 {
			return x
		}

		ub := iter * (iter + 1) / 2

		offset := ub - (x - (seedLen))

		x = iter + offset

	}
	return x
}

func run(p passPassword) string {
	runes := []byte{}
	for i := p.start; i < p.start+p.length; i++ {
		runes = append(runes, p.seed[f(int64(len(p.seed)), int64(i))-1])
	}
	return string(runes)
}

// old solution
func part1() {
	using := example
	space := (using.length + using.start)
	buf := make([]rune, space+(space/4))
	copy(buf, []rune(using.seed))
	offset := len(using.seed) - 1
	iter := 1
	tail := (iter * (iter + 1)) / 2
	for tail < using.length+using.start {
		fmt.Println(iter)
		tail = ((iter * (iter + 1)) / 2) + offset
		fmt.Println(tail)
		for i, c := range buf[iter-1 : iter+iter-1] {
			buf[tail-i] = c
		}
		iter++
	}

	fmt.Println("answer: ", string(buf[using.start-1:using.start+using.length-1]))
}

func main() {
	fmt.Println(run(input))
	fmt.Println(run(input2))
}
