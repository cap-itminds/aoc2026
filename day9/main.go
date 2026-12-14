package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

type encoding_t uint8

type point struct {
	x, y int
}

type queue struct {
	q    []*point
	tail int
	head int
}

func initQueue() queue {
	return queue{
		q:    []*point{},
		tail: -1,
		head: 0,
	}
}

func (q *queue) add(x, y int) {
	q.q = append(q.q, &point{x: x, y: y})
	q.tail++
}

func (q *queue) pop() {
	q.q[q.head] = q.q[q.tail]
	q.q[q.tail] = nil
	q.tail--
}

func (q *queue) reset() {
	q.head = 0
}

func (q *queue) get() *point {
	return q.q[q.head]
}

func (q *queue) next() {
	q.head++
}

const (
	taken encoding_t = 1 << 0
	up    encoding_t = 1 << 1
	down  encoding_t = 1 << 2
	right encoding_t = 1 << 3
	left  encoding_t = 1 << 4

	_F encoding_t = right | down
	_L encoding_t = right | up
	_7 encoding_t = left | down
	_J encoding_t = left | up

	HORI encoding_t = left | right
	VERT encoding_t = up | down

	ALL encoding_t = up | down | right | left
)

func print(mtrx *[][]encoding_t) {
	for _, row := range *mtrx {
		for _, cell := range row {
			switch (cell | 1) & 0b11111 {
			case VERT | taken:
				// fmt.Print(" |", VERT, cell)
				fmt.Print(" |")
			case HORI | taken:
				fmt.Print(" -")
			case _F | taken:
				fmt.Print(" F")
			case _7 | taken:
				fmt.Print(" 7")
			case _L | taken:
				fmt.Print(" L")
			case _J | taken:
				fmt.Print(" J")
			case 0b11111:
				fmt.Print(" .")
			case 1:
				fmt.Print(" #")
			}
		}
		fmt.Println()

	}
}

func getCost(e encoding_t, x, y int) uint64 {

	var printCost uint64 = 1

	switch e & ALL {
	case VERT:
		printCost *= 2
	case HORI:
		printCost *= 3
	case _F:
		printCost *= 5
	case _7:
		printCost *= 7
	case _L:
		printCost *= 11
	case _J:
		printCost *= 13
	default:
		return 0
	}

	printCost *= (1 + uint64(x) + (uint64(y) * 1000))
	return printCost
}

type board struct {
	cost  uint64
	mtrx  [][]encoding_t
	queue queue
}

func initBoard(fileName string) (board, error) {

	file, err := os.Open("./input.txt")
	if err != nil {
		return board{}, err

	}
	defer file.Close()

	r := bufio.NewReader(file)

	mtrx := [][]encoding_t{}
	queue := initQueue()
	var cost uint64 = 0

	for {
		l, _, rerr := r.ReadLine()
		if rerr == io.EOF {
			break

		}
		if rerr != nil {
			fmt.Println(rerr)
			panic(1)
		}

		mtrx = append(mtrx, make([]encoding_t, len(l)))
		mtrx_l := len(mtrx) - 1
		for i, char := range l {
			switch char {
			case '.':
				mtrx[mtrx_l][i] = ALL
				queue.add(mtrx_l, i)

			case 'F':
				mtrx[mtrx_l][i] = _F | taken
			case 'L':
				mtrx[mtrx_l][i] = _L | taken
			case '7':
				mtrx[mtrx_l][i] = _7 | taken
			case 'J':
				mtrx[mtrx_l][i] = _J | taken

			case '|':
				mtrx[mtrx_l][i] = VERT | taken
			case '-':
				mtrx[mtrx_l][i] = HORI | taken

			case '#':
				mtrx[mtrx_l][i] = taken
			case '\n':
			default:
				fmt.Println("Unknown char: ", char)
				panic(1)
			}
			cost += getCost(mtrx[mtrx_l][i], mtrx_l, i)
		}

	}

	return board{cost: cost, mtrx: mtrx, queue: queue}, nil
}

func check(mtrx *[][]encoding_t, p *point) (product encoding_t, ok bool) {
	LIM_X := len(*mtrx)
	LIM_Y := len((*mtrx)[0])

	var (
		north encoding_t = 1
		south encoding_t = 1
		east  encoding_t = 1
		west  encoding_t = 1
	)

	// ambiguoity score
	var ambigousPoints encoding_t = 0

	take := func(x, y int, mask encoding_t) encoding_t {
		value := (*mtrx)[x][y]
		if value == ALL {
			ambigousPoints |= mask
		}

		return value & mask
	}

	// take the "inverse" of the direction we're checking
	if p.y < LIM_Y-1 {
		east = take(p.x, p.y+1, left)
	}

	if p.y > 0 {
		west = take(p.x, p.y-1, right)
	}

	if p.x > 0 {
		north = take(p.x-1, p.y, down)
	}

	if p.x < LIM_X-1 {
		south = take(p.x+1, p.y, up)
	}

	product = north ^ south ^ east ^ west

	// if 4 free spots, or 4 taken spots, cant determine anything
	if product&(^ambigousPoints&ALL) == ALL || product&ambigousPoints == ALL {
		return
	}

	// check for welldefined directions
	switch product & ALL {
	case up | down:
		// fmt.Println("real vert")
		return VERT, true
	case right | left:
		return HORI, true
	case up | left: // allow 'F'
		return _F, true
	case right | up: // allow '7'
		return _7, true
	case down | left: // allow 'L'
		return _L, true
	case down | right: // allow 'J'
		return _J, true
	}

	// check for connections on "real" points
	all_real_points := (product & ((^ambigousPoints) & ALL)) & ALL
	switch all_real_points {
	case up | down:
		return VERT, true
	case right | left:
		return HORI, true
	case up | left: // allow 'F'
		return _F, true
	case right | up: // allow '7'
		return _7, true
	case down | left: // allow 'L'
		return _L, true
	case down | right: // allow 'J'
		return _J, true
	}

	return 0, false

}

func reduceNonAmbigiousPoints(b *board) {

	walks := 1

	// reduce to ambigious points
	for walks > 0 {
		walks = 0

		next := b.queue.get()

		for next != nil {
			if encoded, ok := check(&b.mtrx, next); ok {
				b.cost += getCost(encoded, next.x, next.y)
				(*b).mtrx[next.x][next.y] = encoded | taken
				b.queue.pop()

				walks++
			} else {
				b.queue.next()
			}

			next = b.queue.get()
		}
		b.queue.reset()
	}
}

func part1(board *board) {
	fmt.Println(board.cost)
}

func main() {
	board, err := initBoard("./input.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	reduceNonAmbigiousPoints(&board)

	part1(&board)
}
