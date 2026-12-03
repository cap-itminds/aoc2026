package part2

import (
	"bufio"
	"fmt"
	"io"
	"slices"
)

var seen [512][512]bool

var rows [][]uint = [][]uint{}

type set struct {
	a, b point
}

type point struct {
	x, y int
}

func add(p1, p2 point) point {
	return point{
		x: p1.x + p2.x,
		y: p1.y + p2.y,
	}
}

func calc() int {
	s := []set{}
	for i, row := range slices.Backward(rows) {
		for _, dot := range row {
			for i2, row2 := range slices.Backward(rows[:i]) {
				for _, dot2 := range slices.Backward(row2) {
					if dot2 > dot {
						continue
					}

					vec := point{i2 - i, int(dot2) - int(dot)}
					rot_vec := point{vec.y, -vec.x}

					p1 := add(point{i, int(dot)}, rot_vec)
					p2 := add(point{i2, int(dot2)}, rot_vec)

					if p1.x < 0 || p1.y < 0 {
						continue
					}

					if p2.x < 0 || p2.y < 0 {
						continue
					}

					s = append(s, set{
						a: p1, b: p2,
					})
				}
			}
		}
	}

	count := 0

	for _, ps := range s {
		if seen[ps.a.x][ps.a.y] && seen[ps.b.x][ps.b.y] {
			count++
		}
	}

	return count
}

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

func Run(r *bufio.Reader) {
	if rerr := parse(r); rerr != nil {
		return
	}

	fmt.Println(calc())
}
