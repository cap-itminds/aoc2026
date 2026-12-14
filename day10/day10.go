package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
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

	var sum T_DIST = 1
	var V []vertex = build(r)
	for len(V) > 0 {
		sum *= dist(&group{V})
		V = build(r)
	}
	fmt.Println(sum)
}

type T_ID int
type T_VERTEX uint8
type T_DIST uint

const (
	SINK   T_VERTEX = 1
	SOURCE T_VERTEX = 2
	PATH   T_VERTEX = 3
)

type (
	point struct {
		x, y int
	}

	edge struct {
		v, w T_ID
	}

	vertex struct {
		id T_ID
		E  []*edge
		t  T_VERTEX
		p  point
		d  T_DIST
	}

	queuedVertex struct {
		prio int16
		v    *vertex
	}

	group struct {
		V []vertex
	}
)

func (v *vertex) setDist(d T_DIST) {
	v.d = d
}

func (qv *queuedVertex) setPrio(p int16) {
	qv.prio = p
}

func (p *point) isEqual(p2 point) bool {
	return p.x == p2.x && p.y == p2.y
}

func (p *point) up() point {
	return point{x: p.x - 1, y: p.y}
}

func (p *point) back() point {
	return point{x: p.x, y: p.y - 1}
}

func build(r *bufio.Reader) []vertex {
	V := []vertex{}

	row := 0
	var curr_id T_ID = 0

	for {
		l, _, rerr := r.ReadLine()
		if rerr == io.EOF {
			break
		}

		// regions are divided by empty lines
		if len(l) == 0 {
			return V
		}

		if rerr != nil {
			fmt.Println(rerr)
			panic(1)
		}

		for col, char := range l {
			v := vertex{
				id: curr_id,
				p:  point{x: row, y: col},
				E:  []*edge{},
				t:  0,
			}

			switch char {
			case '@':
				v.t = SOURCE
				v.d = 0
			case 'S':
				v.t = SINK
				v.d = 1 << 14
			case '.':
				v.t = PATH
				v.d = 1<<14 - 1
			default:
				continue
			}

			for i, _v := range V {
				if _v.p.isEqual(v.p.up()) || _v.p.isEqual(v.p.back()) {
					e := edge{v.id, _v.id}
					e2 := edge{_v.id, v.id}
					V[i].E = append(_v.E, &e2)
					v.E = append(v.E, &e)
				}
			}

			V = append(V, v)
			curr_id++

		}
		row++
	}

	return V
}

func getNext(queue *[]*queuedVertex) *queuedVertex {
	var _min int16 = int16(^uint16(0) >> 1)
	var _qv *queuedVertex = nil
	for _, qv := range *queue {
		if qv.prio > 0 && qv.prio < _min {
			_min = qv.prio
			_qv = qv
		}
	}

	return _qv
}

func dist(G *group) T_DIST {
	queue := make([]*queuedVertex, len(G.V))
	for i, v := range G.V {
		queue[i] = &queuedVertex{prio: int16(^uint16(0)>>1) - 2, v: &v}
		if v.t == SOURCE {
			queue[i].prio = 1
		}
	}

	var qv *queuedVertex = getNext(&queue)
	for qv != nil {
		(*qv).prio = 0
		for _, e := range qv.v.E {
			// fmt.Println("looking at", e.w.d, e.v.d)
			alt := min(G.V[e.w].d, G.V[e.v].d) + 1

			if alt < G.V[e.w].d {
				G.V[e.w].setDist(alt)

			decrease_loop:
				for i := range len(queue) {
					if G.V[e.w].id == queue[i].v.id {
						(*queue[i]).setPrio(int16(alt))
						break decrease_loop
					}
				}
			}

		}

		qv = getNext(&queue)
	}

	var sum T_DIST = 0
	for _, v := range G.V {
		if v.t == SINK {
			sum += v.d
		}
	}
	return sum
}
