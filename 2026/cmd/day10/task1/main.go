package main

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"time"
)

var inputPath = path.Join("inputs", "day10", "input.txt")

const (
	PATH    = byte('.')
	CRYSTAL = byte('#')
	ROBOT   = byte('@')
	SHELTER = byte('S')
)

func task1() {
	input, err := os.ReadFile(inputPath)
	if err != nil {
		panic(err)
	}

	result := 1
	for region := range bytes.SplitSeq(bytes.TrimSpace(input), []byte("\n\n")) {
		grid := bytes.Split(region, []byte{'\n'})
		robotLocations := [][2]int{}
		for r, row := range grid {
			for c, cell := range row {
				if cell == ROBOT {
					robotLocations = append(robotLocations, [...]int{r, c})
				}
			}
		}

		gridResult := 0
		for _, robot := range robotLocations {
			gridResult += findMinPath(grid, robot)
		}
		result *= gridResult
	}

	fmt.Println(result)
}

type pathQueueItem struct {
	pos          [2]int
	instructions int
}

func findMinPath(grid [][]byte, robot [2]int) int {
	visited := [][]bool{}
	for _, row := range grid {
		visitedRow := []bool{}
		for range row {
			visitedRow = append(visitedRow, false)
		}
		visited = append(visited, visitedRow)
	}

	queue := []pathQueueItem{{robot, 0}}
	visited[robot[0]][robot[1]] = true
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		if grid[curr.pos[0]][curr.pos[1]] == SHELTER {
			return curr.instructions
		}

		for _, nextStep := range getNextSteps(curr.pos) {
			nextR, nextC := nextStep[0], nextStep[1]
			if grid[nextR][nextC] == CRYSTAL || visited[nextR][nextC] {
				continue
			}

			visited[nextR][nextC] = true
			queue = append(queue, pathQueueItem{nextStep, curr.instructions + 1})
		}
	}

	return 0
}

func getNextSteps(pos [2]int) [4][2]int {
	return [4][2]int{
		{pos[0] - 1, pos[1]},
		{pos[0] + 1, pos[1]},
		{pos[0], pos[1] - 1},
		{pos[0], pos[1] + 1},
	}
}

func main() {
	start := time.Now()
	task1()
	fmt.Printf("Done in %v\n", time.Since(start))
}
