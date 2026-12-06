package main

import (
	"bufio"
	"fmt"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
)

var inputPath = path.Join("inputs", "day06", "input.txt")

const TARGET = 2026

var (
	coords = [3][2]int{
		{47, 30},
		{29, 59},
		{56, 35},
	}
)

func task2() {
	file, err := os.Open(inputPath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	connections := map[int]map[int]bool{}
	for scanner.Scan() {
		line := scanner.Text()
		sections := strings.Split(line, "-")
		src, err := strconv.Atoi(sections[0])
		if err != nil {
			panic(err)
		}
		if _, ok := connections[src]; !ok {
			connections[src] = map[int]bool{}
		}
		for dest := range strings.SplitSeq(sections[1], ",") {
			dest, err := strconv.Atoi(dest)
			if err != nil {
				panic(err)
			}

			connections[src][dest] = true
			if _, ok := connections[dest]; !ok {
				connections[dest] = map[int]bool{}
			}
			connections[dest][src] = true
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	var corner int
	for node, asc := range connections {
		if len(asc) == 2 {
			corner = node
			break
		}
	}

	// Row by Row (Edge), recreate the whole original grid, this may be oriented wrong!
	grid := [][]int{}
	firstRowDone := false
	currEdge := corner
	i := -1
gridRecreator9000:
	for {
		nextEdge := -1
	edgeFinder:
		for node, connected := range connections[currEdge] {
			if !connected {
				continue
			}
			if !firstRowDone {
				nextEdge = node
				break edgeFinder
			}

			for _, connected := range connections[node] {
				// neigbour was on a previous edge that has been formed and therefore connection was set to false
				if !connected {
					continue edgeFinder
				}
			}
			nextEdge = node
		}
		if currEdge == -1 {
			break gridRecreator9000
		}

		marker := nextEdge

		grid = append(grid, []int{currEdge})
		i++

		// recreate the whole row
		for {
			nextNodeInCurrentEdge := -1
			nextMarker := -1
			for node, conn := range connections[currEdge] {
				if !conn || node == marker {
					continue
				}
				nextNodeInCurrentEdge = node
			}
			// remove connections from current node
			for conn := range connections[currEdge] {
				connections[currEdge][conn] = false
				connections[conn][currEdge] = false
			}

			for node, conn := range connections[nextNodeInCurrentEdge] {
				if !conn {
					continue
				}
				if connections[node][marker] {
					nextMarker = node
					break
				}
			}
			if nextNodeInCurrentEdge == -1 { // End of row reached
				currEdge = nextEdge
				firstRowDone = true
				break
			}

			grid[i] = append(grid[i], nextNodeInCurrentEdge)
			currEdge = nextNodeInCurrentEdge
			marker = nextMarker
		}
	}

	// Get all possible orientations so we can find the actual one
	orientations := [][][]int{}
	for _, transform := range []struct{ transpose, vflip, hflip bool }{
		{false, false, false},
		{false, false, true},
		{false, true, false},
		{false, true, true},
		{true, false, false},
		{true, false, true},
		{true, true, false},
		{true, true, true},
	} {
		newGrid := cloneGrid(grid)
		if transform.transpose {
			tmp := cloneGrid(newGrid)
			for i, row := range tmp {
				for j, val := range row {
					newGrid[j][i] = val
				}
			}
		}
		if transform.vflip {
			slices.Reverse(newGrid)
		}
		if transform.hflip {
			for _, row := range newGrid {
				slices.Reverse(row)
			}
		}

		orientations = append(orientations, newGrid)
	}

	var actualGrid [][]int
	dr, dc := 0, 0
orientationFinder9000:
	for _, orientation := range orientations {
		currCoords := [3][2]int{{}, {}, {}}
		for r, row := range orientation {
			for c, val := range row {
				switch val {
				case 1:
					currCoords[0] = [2]int{r, c}
				case 2:
					currCoords[1] = [2]int{r, c}
				case 3:
					currCoords[2] = [2]int{r, c}
				}
			}
		}
		for i := range coords {
			for j := range coords[i+1:] {
				if (coords[i][0]-coords[j][0] != currCoords[i][0]-currCoords[j][0]) || (coords[i][1]-coords[j][1] != currCoords[i][1]-currCoords[j][1]) {
					continue orientationFinder9000
				}
			}
		}

		actualGrid = orientation
		dr = coords[0][0] - currCoords[0][0]
		dc = coords[0][1] - currCoords[0][1]
		break orientationFinder9000
	}

	result := ""
coordFinder:
	for r, row := range actualGrid {
		for c, val := range row {
			if val == TARGET {
				result = fmt.Sprintf("%v,%v", r+dr, c+dc)
				break coordFinder
			}
		}
	}

	fmt.Println(result)
}

func cloneGrid(grid [][]int) [][]int {
	newGrid := make([][]int, len(grid))
	for i, row := range grid {
		newGrid[i] = slices.Clone(row)
	}
	return newGrid
}

func main() {
	start := time.Now()
	task2()
	fmt.Printf("Done in %v\n", time.Since(start))
}
