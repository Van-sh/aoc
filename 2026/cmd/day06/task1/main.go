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

var inputPath = path.Join("inputs", "day06", "input.txt")

func task1() {
	file, err := os.Open(inputPath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	grid := map[int]map[int]bool{}
	for scanner.Scan() {
		line := scanner.Text()
		sections := strings.Split(line, "-")
		src, err := strconv.Atoi(sections[0])
		if err != nil {
			panic(err)
		}
		if _, ok := grid[src]; !ok {
			grid[src] = map[int]bool{}
		}
		for dest := range strings.SplitSeq(sections[1], ",") {
			dest, err := strconv.Atoi(dest)
			if err != nil {
				panic(err)
			}

			grid[src][dest] = true
			if _, ok := grid[dest]; !ok {
				grid[dest] = map[int]bool{}
			}
			grid[dest][src] = true
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	corners := []int{}
	distance := map[int]uint{}
	for node, asc := range grid {
		if len(asc) == 2 {
			corners = append(corners, node)
			distance[node] = 0
		}
	}

	queue := corners
	for len(queue) > 0 {
		next := queue[0]
		queue = queue[1:]

		dist := distance[next]
		for neighbour := range grid[next] {
			if _, ok := distance[neighbour]; !ok {
				distance[neighbour] = dist + 1
				queue = append(queue, neighbour)
			}
		}
	}

	maxDist, center := uint(0), -1

	for node, dist := range distance {
		if dist > maxDist {
			center = node
			maxDist = dist
		}
	}

	fmt.Println(center)
}

func main() {
	start := time.Now()
	task1()
	fmt.Printf("Done in %v\n", time.Since(start))
}
