package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"path"
	"strconv"
	"strings"
	"time"
)

var inputPath = path.Join("inputs", "day07", "input.txt")

const TARGET = "SHOVEL"

var instructions = map[string][]string{}
var coords = map[string][2]int{}

func task1() {
	file, err := os.Open(inputPath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		segments := strings.Split(line, " ")
		instructions[segments[0]] = segments[2:]
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	result := findCoords(TARGET)

	fmt.Printf("%v,%v\n", result[0], result[1])
}

func findCoords(target string) [2]int {
	if coord, ok := coords[target]; ok {
		return coord
	}

	loc, ok := instructions[target]
	if !ok {
		panic(fmt.Errorf("Invalid target: %v", target))
	}

	result := [...]int{math.MinInt, math.MinInt}
	switch loc[0] {
	case "at":
		coordsString := strings.Split(loc[1], ",")
		for i := range 2 {
			tmp, err := strconv.Atoi(coordsString[i])
			if err != nil {
				panic(fmt.Errorf("Unable to convert coord %v of %v to int",
					coordsString[i], coordsString))
			}
			result[i] = tmp
		}
	case "between":
		coordsX := findCoords(loc[1])
		coordsY := findCoords(loc[3])
		for i := range 2 {
			result[i] = coordsX[i] + (coordsY[i]-coordsX[i])/2
		}
	default:
		baseCoords := findCoords(loc[2])

		offsetString := strings.Split(loc[0], ",")
		for i := range 2 {
			tmp, err := strconv.Atoi(offsetString[i])
			if err != nil {
				panic(fmt.Errorf("Unable to convert coord %v of %v to int",
					offsetString[i], offsetString))
			}
			result[i] = baseCoords[i] + tmp
		}
	}

	coords[target] = result
	return result
}

func main() {
	start := time.Now()
	task1()
	fmt.Printf("Done in %v\n", time.Since(start))
}
