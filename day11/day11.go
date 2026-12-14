package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("./input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return

	}
	defer file.Close()
	var _min int16 = int16(^uint16(0) >> 1)
	fmt.Println(_min)

	r := bufio.NewReader(file)
	fs := read(r)
	fmt.Println(fs)
	fmt.Println(apply(2026, fs))
}

type (
	T_NUM int64

	cond struct {
		neg bool
		n   T_NUM
	}

	f struct {
		right T_NUM
		mul   T_NUM
		*cond
	}
)

func (c *cond) check(a T_NUM) bool {
	if c.neg {
		a = -a
	}

	return a < c.n
}
func (f *f) apply(a T_NUM) T_NUM {
	if f.cond == nil || f.check(a) {
		return (a + f.right*f.mul) * f.mul
	}
	return a
}

func read(r *bufio.Reader) []f {
	fs := []f{}
	for {
		l, _, rerr := r.ReadLine()
		if rerr == io.EOF {
			break
		}

		if rerr != nil {
			fmt.Println(rerr)
			panic(1)
		}

		splits := strings.Split(string(l), " ")

		_val := splits[4]
		var neg T_NUM = 1

		if splits[4] == "acc" {
			_val = splits[2]
		}

		if splits[3] == "-" {
			neg = -1
		}

		parsed, err := strconv.ParseInt(_val, 10, 64)

		if err != nil {
			fmt.Println(err)
			panic(1)
		}

		f := f{
			right: T_NUM(parsed),
			mul:   neg,
		}

		if len(splits) > 5 {
			cond_parsed, c_err := strconv.ParseInt(splits[8], 10, 64)
			if c_err != nil {
				fmt.Println(c_err)
				panic(1)
			}
			f.cond = &cond{
				neg: splits[7] == ">",
				n:   T_NUM(cond_parsed),
			}
			if f.neg {
				f.n = -f.n
			}
		}

		fs = append(fs, f)
	}
	return fs

}

func apply(_acc T_NUM, fs []f) T_NUM {
	acc := _acc

	for _, f := range fs {
		acc = f.apply(acc)
	}

	return acc
}
