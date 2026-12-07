package main

import (
	"bufio"
	"fmt"
	"os"
	"path"
	"strconv"
	"strings"
	"time"
)

var inputPath = path.Join("inputs", "day07", "input.txt")

const TARGET = "X"

func task2() {
	file, err := os.Open(inputPath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	eqns := []map[string]float64{}
	coords := [][2]float64{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		segments := strings.Split(line, " ")

		switch segments[2] {
		case "at":
			coords = append(coords, parseCoord(segments[3]))
			eqns = append(eqns, map[string]float64{segments[0]: 1}) // Value is already correct
		case "between":
			coords = append(coords, [2]float64{0, 0})
			eqns = append(eqns, map[string]float64{segments[0]: 1, segments[3]: -0.5, segments[5]: -0.5}) // Value has half of both nodes subtracted
		default:
			coords = append(coords, parseCoord(segments[2]))
			eqns = append(eqns, map[string]float64{segments[0]: 1, segments[4]: -1}) // value has the other node subtracted
		}

	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	for eqnIdx, eqn := range eqns {
		nodeToSolve := ""
		var coeffOfNodeToSolve float64
		for node, coeff := range eqn {
			if coeff != 0 {
				nodeToSolve = node
				coeffOfNodeToSolve = coeff
				break
			}
		}

		// Row transform to make the coeff of selected node 1
		for node := range eqn {
			eqn[node] /= coeffOfNodeToSolve
		}
		for i := range coords[eqnIdx] {
			coords[eqnIdx][i] /= coeffOfNodeToSolve
		}

		// Row transforms to make the coeff of selected node in all other rows 0
		for eqnJdx, otherEqn := range eqns {
			coeffToSubtract, ok := otherEqn[nodeToSolve]
			if !ok || eqnIdx == eqnJdx {
				continue
			}

			for node, val := range eqn {
				if _, ok := otherEqn[node]; !ok {
					otherEqn[node] = 0
				}
				otherEqn[node] -= val * coeffToSubtract
			}
			for i, val := range coords[eqnIdx] {
				coords[eqnJdx][i] -= val * coeffToSubtract
			}
		}
	}

	result := [...]float64{0, 0}
	for i, eqn := range eqns {
		if val, ok := eqn[TARGET]; ok && val == 1 {
			result = coords[i]
		}
	}

	fmt.Printf("%v,%v\n", result[0], result[1])
}

func parseCoord(str string) [2]float64 {
	coordString := strings.Split(str, ",")
	coord := [...]float64{0, 0}
	for i := range 2 {
		tmp, err := strconv.ParseFloat(coordString[i], 64)
		if err != nil {
			panic(fmt.Errorf("Unable to convert coord %v of %v to int",
				coordString[i], coordString))
		}
		coord[i] = tmp
	}

	return coord
}

func main() {
	start := time.Now()
	task2()
	fmt.Printf("Done in %v\n", time.Since(start))
}
