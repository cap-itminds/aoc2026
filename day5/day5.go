package main

import (
	"fmt"
	"strconv"
	"strings"
)

func bksp(a int) int {
	return a / 10
}

func concat2(a int) int {
	return (a * 10) + 2
}

func concat9(a int) int {
	return (a * 10) + 9
}

func switchInts(a int, s1, s2 string) int {
	s := strings.ReplaceAll(strconv.Itoa(a), s1, s2)

	_a, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		fmt.Println(err)
		panic(1)
	}

	return int(_a)
}

func switch0to4(a int) int {
	return switchInts(a, "0", "4")
}

func switch1to9(a int) int {
	return switchInts(a, "1", "9")
}

func mul6(a int) int {
	return a * 6
}

func mul9(a int) int {
	return a * 9
}

func div2(a int) int {
	return a / 2
}

func oct(a int) int {
	if a == 0 {
		return 0
	}

	_a := a
	_s := ""

	for _a > 0 {
		_s = strconv.Itoa(7&_a) + _s
		_a >>= 3
	}

	__a, err := strconv.ParseInt(_s, 10, 32)
	if err != nil {
		fmt.Println(err)
		panic(1)
	}

	return int(__a)
}

type operation func(int) int
type opList []operation

func apply(a int, fs ...operation) int {
	_a := a
	for _, f := range fs {
		_a = f(_a)
	}
	return _a
}

func part1() int {
	ops := opList{
		bksp, concat2, concat9, switch0to4, mul9, div2, oct, mul6, switch1to9,
	}
	sum := 0

	distinct := map[int]bool{}

	for _, first := range ops {
		for _, second := range ops {
			for _, third := range ops {
				res := apply(0, first, second, third)
				if _, ok := distinct[res]; !ok {
					sum += res
					distinct[res] = true
				}
			}
		}
	}

	return sum
}

func use(ops opList, a int, dist *map[int]bool) {
	if _, exists := (*dist)[a]; exists {
		return
	}

	(*dist)[a] = true

	for _, op := range ops {
		_a := op(a)
		if _a == a || _a >= 10000 {
			continue
		}
		use(ops, _a, dist)
	}
}

func part2() int {
	ops := opList{
		bksp, concat2, concat9, switch0to4, mul9, div2, oct, mul6, switch1to9,
	}

	distinct := map[int]bool{}

	use(ops, 0, &distinct)

	sum := 0
	for k := range distinct {
		sum += k
	}

	return sum
}

func main() {
	fmt.Println(part1())
	fmt.Println(part2())
}
