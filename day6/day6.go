package main

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"

	"os"
)

type bufferedQueue[T any] struct {
	curr *[]T
	main []T
	alt  []T
}

func initQueue[T any](a []T) bufferedQueue[T] {
	out := bufferedQueue[T]{}
	out.main = a
	out.alt = []T{}
	out.curr = &a
	return out
}

func (bq *bufferedQueue[T]) Get() []T {
	return *bq.curr
}

func (bq *bufferedQueue[T]) Swap() *[]T {
	if bq.curr == &bq.main {
		bq.main = []T{}
		bq.curr = &bq.alt
	} else {
		bq.alt = []T{}
		bq.curr = &bq.main
	}

	return bq.curr
}

func (bq *bufferedQueue[T]) Buffer(t T) {
	if bq.curr == &bq.main {
		bq.alt = append(bq.alt, t)
	} else {
		bq.main = append(bq.main, t)
	}
}

type node struct {
	E   []*node
	d   int
	v   string
	vis bool
	pos struct {
		x, y int
		set  bool
	}
}

var m map[string]*node = map[string]*node{}

func build(r *bufio.Reader) {
	for {
		l, _, rerr := r.ReadLine()
		if rerr == io.EOF {
			break
		}

		if rerr != nil {
			fmt.Println(rerr)
			panic(1)
		}

		splits := strings.Split(string(l), "-")
		if _, ok := m[splits[0]]; !ok {
			m[splits[0]] = &node{v: splits[0]}
		}

		n := m[splits[0]]
		for conn := range strings.SplitSeq(splits[1], ",") {
			if _, ok := m[conn]; !ok {
				m[conn] = &node{v: conn}
			}

			neighbour := m[conn]
			n.E = append(n.E, neighbour)
			neighbour.E = append(neighbour.E, n)
		}
	}
}

func calcDepth() {
	var queue bufferedQueue[*node]

	{
		q := []*node{}
		for _, v := range m {
			if len(v.E) == 2 {
				q = append(q, v)
				v.d = 1
			}
		}
		queue = initQueue(q)
	}

	for {
		if len(queue.Get()) == 0 {
			break
		}
		for _, e := range queue.Get() {
			for _, nb := range e.E {
				if nb.d > e.d+1 || nb.d == 0 {
					nb.d = e.d + 1
					queue.Buffer(nb)
				}
			}
		}

		queue.Swap()
	}
}

func part1() {
	// assume graph is built
	max := 0
	var maxn string
	for k, v := range m {
		if v.d > max {
			max = v.d
			maxn = k
		}

	}

	fmt.Println("Node with longest distance:", maxn)
	fmt.Println("Distance:", max)
}

type point struct {
	x, y int
}

func move(p point) []point {
	return []point{
		{p.x - 1, p.y}, {p.x, p.y + 1}, {p.x + 1, p.y}, {p.x, p.y - 1},
	}
}

func (p *point) isValid(limX, limY int) bool {
	return p.x >= 0 && p.y >= 0 && p.x < limX && p.y < limY
}

type cand struct {
	origin point
	pos    point
	*node
}

func check(mat *[LIM_X][LIM_Y]*node, node *node, p point) bool {

	// fmt.Println("Checking if valid: ", node.v, "at", p.x, ",", p.y)
	matches := 0
	dirs := move(p)
	up := dirs[0]
	left := dirs[3]
	if !up.isValid(LIM_X, LIM_Y) {
		matches++
	}

	if !left.isValid(LIM_X, LIM_Y) {
		matches++
	}

	if matches == 2 {
		return true
	}

	for _, nb := range node.E {
		if up.isValid(LIM_X, LIM_Y) && mat[up.x][up.y] == nb {
			matches++
		}

		if left.isValid(LIM_X, LIM_Y) && mat[left.x][left.y] == nb {
			matches++
		}
	}

	return matches == 2
}

const LIM_X = 400
const LIM_Y = 400

func part2() {
	// assume graph is built
	var first *node
	for _, v := range m {
		if len(v.E) == 2 && first == nil {
			first = v
		}
		if len(v.E) == 2 {
			fmt.Println(v.v)
		}
	}
	return

	if first == nil {
		fmt.Println("failed to find corner")
		panic(1)
	}

	mtrx := [LIM_X][LIM_Y]*node{}

	queue := initQueue([]*cand{{
		origin: point{0, 0},
		pos:    point{0, 0},
		node:   first,
	}})

	loops := 400

	for loops > 0 {
		// fmt.Println("Length: ", len(*queue.curr))
		if len(queue.Get()) == 0 {
			break
		}

		for _, n := range queue.Get() {
			mtrx[n.pos.x][n.pos.y] = n.node
			(*n).vis = true

			dirs := move(n.pos)
			down := &dirs[2]
			right := &dirs[1]

			sort.Slice(n.E, func(i, j int) bool {
				return n.E[i].d < n.E[j].d
			})

			for _, nb := range n.E {
				if nb.vis {
					continue
				}

				if down != nil && check(&mtrx, nb, *down) {
					// fmt.Println("Adding down: ", nb.v)
					nb.vis = true
					queue.Buffer(
						&cand{
							origin: n.pos,
							pos:    *down,
							node:   nb,
						},
					)

					down = nil

				} else if right != nil && check(&mtrx, nb, *right) {
					// fmt.Println("Adding right: ", nb.v)
					nb.vis = true
					queue.Buffer(
						&cand{
							origin: n.pos,
							pos:    *right,
							node:   nb,
						},
					)

					right = nil

				}
			}
		}
		loops--

		queue.Swap()
	}

	for i, row := range mtrx {
		fmt.Print(i, ":")
		if row[0] == nil {
			break
		}

		for _, cell := range row {
			if cell != nil {
				fmt.Printf(" %4s", cell.v)
			} else {
				fmt.Print("     ")
			}
		}
		fmt.Println()
	}
}

func part3() {
	var first *node
	for _, v := range m {
		if len(v.E) == 2 && first == nil {
			first = v // find some starting point of an arbitrary corner
		}
	}

	// place corner and set direction for neightbours
	first.pos = struct {
		x   int
		y   int
		set bool
	}{0, 0, true}

	first.E[0].pos = struct {
		x   int
		y   int
		set bool
	}{1, 0, true}

	first.E[1].pos = struct {
		x   int
		y   int
		set bool
	}{0, 1, true}

	queue := initQueue(append(first.E[1].E, first.E[0].E...))

	for {
		if len(queue.Get()) == 0 {
			break
		}

		for _, n := range queue.Get() {
			if n.pos.set {
				continue
			}

			(*n).pos.set = true

			lockedNeighbours := []*node{}
			remNeighbours := []*node{}
			for _, nb := range n.E {
				if nb.pos.set {
					lockedNeighbours = append(lockedNeighbours, nb)
				} else {
					remNeighbours = append(remNeighbours, nb)
				}
			}

			switch len(lockedNeighbours) {
			case 1:
				if lockedNeighbours[0].pos.y != 0 && lockedNeighbours[0].pos.x != 0 {
					fmt.Println("no clue what to do with", n)
					for _, __e := range n.E {
						fmt.Println(__e)
					}
					fmt.Println("single neighbour with offset on both x and y:", lockedNeighbours[0])
					for _, __n := range m {
						if __n.pos.set {
							fmt.Println(__n)
						}
					}
					panic(50)
				}

				if lockedNeighbours[0].pos.x != 0 {
					(*n).pos.x = lockedNeighbours[0].pos.x + 1
					(*n).pos.y = 0
				} else if lockedNeighbours[0].pos.y != 0 {
					(*n).pos.x = 0
					(*n).pos.y = lockedNeighbours[0].pos.y + 1
				}

				(*n).pos.set = true

			case 2:
				x := max(lockedNeighbours[0].pos.x, lockedNeighbours[1].pos.x)
				y := max(lockedNeighbours[0].pos.y, lockedNeighbours[1].pos.y)

				(*n).pos.x = x
				(*n).pos.y = y
				(*n).pos.set = true
			default:
				fmt.Println("no clue what to do with", n)
				for _, _nb := range n.E {
					fmt.Println(_nb)
				}
				for _, __n := range m {
					if __n.pos.set {
						fmt.Println(__n)
					}
				}
				panic(30)
			}

			for _, rem := range remNeighbours {
				queue.Buffer(rem)
			}
		}

		queue.Swap()
	}

	var (
		pos1 struct {
			x   int
			y   int
			set bool
		}

		pos2 struct {
			x   int
			y   int
			set bool
		}

		pos3 struct {
			x   int
			y   int
			set bool
		}

		pos2026 struct {
			x   int
			y   int
			set bool
		}
	)

	for _, n := range m {
		switch n.v {
		case "1":
			pos1 = n.pos
		case "2":
			pos2 = n.pos
		case "3":
			pos3 = n.pos
		case "2026":
			pos2026 = n.pos
		}
	}

	fmt.Println("   1", pos1)
	fmt.Println("   2", pos2)
	fmt.Println("   3", pos3)
	fmt.Println("2026", pos2026)

	fmt.Println("   1", pos1.y, -pos1.x)
	fmt.Println("   2", pos2.y, -pos2.x)
	fmt.Println("   3", pos3.y, -pos3.x)
	fmt.Println("2026", pos2026.y, -pos2026.x)

}

func main() {

	file, err := os.Open("./input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return

	}
	defer file.Close()

	r := bufio.NewReader(file)
	build(r)
	calcDepth()
	part1()
	part3()
}
