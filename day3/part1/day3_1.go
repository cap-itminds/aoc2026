package part1

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
)

type set struct {
	a, b uint
	up   int
}

func powerset(trees []uint, depth int) []set {
	s := []set{}
	for i, r := range trees {
		for _, _r := range trees[i+1:] {
			var diff int = int(_r) - int(r)
			if diff > depth {
				continue
			}

			s = append(s, set{
				a:  r,
				b:  _r,
				up: -diff,
			})
		}
	}
	return s
}

var seen [512][512]bool

var rows [][]uint = [][]uint{}

func parse(r *bufio.Reader) error {
	rows = append(rows, []uint{})
	var rowc, colc uint = 0, 0
	for {

		c, rerr := r.ReadByte()

		if rerr == io.EOF {
			return nil
		}

		if rerr != nil {
			return rerr
		}

		switch c {
		case '#':
			seen[rowc][colc] = true
			rows[rowc] = append(rows[rowc], colc)
			colc++
		case '\n':
			colc = 0
			rowc++
			rows = append(rows, []uint{})
		case '.':
			colc++
		}

	}
}

func calc() int {
	count := 0
	for i, row := range slices.Backward(rows) {
		if len(row) <= 1 {
			continue
		}

		PS := powerset(row, i)
		for _, ps := range PS {
			if seen[i+ps.up][ps.a] && seen[i+ps.up][ps.b] {
				count++
			}
		}
	}

	return count
}

func Run(r *bufio.Reader) {

	if rerr := parse(r); rerr != nil {
		fmt.Println(rerr)
		return
	}

	fmt.Println(calc())
}
