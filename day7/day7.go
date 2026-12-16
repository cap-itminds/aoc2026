package main

import (
	"bufio"
	"fmt"
	"gonum.org/v1/gonum/mat"
	"io"
	"os"
	"strconv"
	"strings"
)

func search(name string) {

	parseNum := func(s string) int64 {
		i, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			fmt.Println(err)
			panic(3)
		}
		return i
	}

	getPos := func(s string) (int64, int64) {
		ps := strings.Split(s, ",")
		px := parseNum(ps[0])
		py := parseNum(ps[1])
		return px, py
	}

	indices := map[string]int{}

	ats := []struct {
		name string
		a    int64
	}{}
	rels := []struct {
		point string
		from  string
		dist  int64
	}{}
	bets := []struct {
		left, center, right string
	}{}

	file, err := os.Open("./input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return

	}
	defer file.Close()

	r := bufio.NewReader(file)

	runningCount := 0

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
		// fmt.Println(len(splits), ":", splits)
		switch len(splits) {
		case 4: // "is at" statement
			x, y := getPos(splits[3])

			point_x := fmt.Sprintf("%s_x", splits[0])
			point_y := fmt.Sprintf("%s_y", splits[0])

			indices[point_x] = runningCount
			runningCount++
			indices[point_y] = runningCount
			runningCount++

			ats = append(ats, struct {
				name string
				a    int64
			}{point_x, x})

			ats = append(ats, struct {
				name string
				a    int64
			}{point_y, y})

		case 5: // "from" statement
			point_x := fmt.Sprintf("%s_x", splits[0])
			point_y := fmt.Sprintf("%s_y", splits[0])

			from_x := fmt.Sprintf("%s_x", splits[4])
			from_y := fmt.Sprintf("%s_y", splits[4])

			x, y := getPos(splits[2])

			rels = append(rels, struct {
				point string
				from  string
				dist  int64
			}{point_x, from_x, x})

			rels = append(rels, struct {
				point string
				from  string
				dist  int64
			}{point_y, from_y, y})

		case 6: // "between" statement

			left_x := fmt.Sprintf("%s_x", splits[3])
			left_y := fmt.Sprintf("%s_y", splits[3])

			center_x := fmt.Sprintf("%s_x", splits[0])
			center_y := fmt.Sprintf("%s_y", splits[0])

			right_x := fmt.Sprintf("%s_x", splits[5])
			right_y := fmt.Sprintf("%s_y", splits[5])

			bets = append(bets, struct {
				left   string
				center string
				right  string
			}{left_x, center_x, right_x})

			bets = append(bets, struct {
				left   string
				center string
				right  string
			}{left_y, center_y, right_y})
		}
	}

	for _, rel := range rels {
		if _, ok := indices[rel.point]; !ok {
			indices[rel.point] = runningCount
			runningCount++
		}

		if _, ok := indices[rel.from]; !ok {
			indices[rel.from] = runningCount
			runningCount++
		}
	}

	for _, bet := range bets {
		for _, name := range []string{bet.left, bet.center, bet.right} {
			if _, ok := indices[name]; !ok {
				indices[name] = runningCount
				runningCount++
			}
		}
	}

	values := [][]float64{}
	results := []float64{}

	for _, at := range ats {
		row := make([]float64, runningCount)
		i := indices[at.name]
		row[i] = 1
		results = append(results, float64(at.a))

		values = append(values, row)
	}

	for _, rel := range rels {
		row := make([]float64, runningCount)

		i := indices[rel.point]
		j := indices[rel.from]

		row[i] = 1
		row[j] = -1
		results = append(results, float64(rel.dist))

		values = append(values, row)
	}

	for _, bet := range bets {
		row1 := make([]float64, runningCount)

		i := indices[bet.left]
		j := indices[bet.center]
		k := indices[bet.right]

		row1[i] = 1
		row1[j] = -2
		row1[k] = 1

		results = append(results, 0)

		values = append(values, row1)
	}

	_values := []float64{}
	for _, row := range values {
		_values = append(_values, row...)
	}

	A := mat.NewDense(len(values), len(values[0]), _values)
	b := mat.NewVecDense(len(results), results)

	// Solve Ax = b
	var x mat.VecDense
	_err := x.SolveVec(A, b)
	if _err != nil {
		fmt.Printf("Error: %v\n", _err)
		return
	}

	key_x := fmt.Sprintf("%s_x", name)
	key_y := fmt.Sprintf("%s_y", name)

	fmt.Println(x.AtVec(indices[key_x]))
	fmt.Println(x.AtVec(indices[key_y]))
}

func main() {
	// part1()
	// part2()
	parts.Run3()
}
