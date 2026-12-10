package main

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path"
	"strings"
	"time"

	"github.com/emirpasic/gods/v2/queues/priorityqueue"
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

		gridResult := findMinPath(grid, robotLocations)
		result *= gridResult
	}

	fmt.Println(result)
}

type pathQueueItem struct {
	positions    [][2]int
	instructions int
}

func findMinPath(grid [][]byte, robots [][2]int) int {
	distancesFromShelters := getDistancesFromShelters(grid)

	queue := priorityqueue.NewWith(func(a, b *pathQueueItem) int {
		maxDistanceForA := 0
		maxDistanceForB := 0
		for i := range a.positions {
			maxDistanceForA = max(maxDistanceForA, distancesFromShelters[a.positions[i][0]][a.positions[i][1]])
			maxDistanceForB = max(maxDistanceForB, distancesFromShelters[b.positions[i][0]][b.positions[i][1]])
		}
		return a.instructions + maxDistanceForA - (b.instructions + maxDistanceForB)
	})
	queued := map[string]int{}

	queue.Enqueue(&pathQueueItem{robots, 0})
	queued[queuedKey(robots)] = 0
	for !queue.Empty() {
		curr, _ := queue.Dequeue()

		allInShelter := true
		for _, pos := range curr.positions {
			if grid[pos[0]][pos[1]] != SHELTER {
				allInShelter = false
				break
			}
		}
		if allInShelter {
			return curr.instructions
		}

		for _, nextStep := range getNextSteps(grid, curr.positions) {
			if instructionCount, ok := queued[queuedKey(nextStep)]; ok && curr.instructions >= instructionCount {
				continue
			}

			queued[queuedKey(nextStep)] = curr.instructions
			queue.Enqueue(&pathQueueItem{nextStep, curr.instructions + 1})
		}
	}

	return 0
}

func queuedKey(state [][2]int) string {
	key := strings.Builder{}
	for _, pos := range state {
		fmt.Fprint(&key, pos)
	}
	return key.String()
}

func getNextSteps(grid [][]byte, positions [][2]int) [4][][2]int {
	result := [4][][2]int{}

	for i, offset := range [...][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		step := [][2]int{}
		for _, pos := range positions {

			newR, newC := pos[0]+offset[0], pos[1]+offset[1]
			if grid[newR][newC] == CRYSTAL {
				step = append(step, pos)
			} else {
				step = append(step, [...]int{newR, newC})
			}
		}
		result[i] = step
	}

	return result
}

type distanceQueueItem struct {
	pos      [2]int
	distance int
}

func getDistancesFromShelters(grid [][]byte) [][]int {
	distancesFromShelters := [][]int{}
	for _, row := range grid {
		distanceRow := []int{}
		for range row {
			distanceRow = append(distanceRow, math.MaxInt)
		}
		distancesFromShelters = append(distancesFromShelters, distanceRow)
	}

	shelterLocations := [][2]int{}
	for r, row := range grid {
		for c, cell := range row {
			if cell == SHELTER {
				shelterLocations = append(shelterLocations, [...]int{r, c})
			}
		}
	}

	for _, shelter := range shelterLocations {
		queue := []distanceQueueItem{{shelter, 0}}

		for len(queue) > 0 {
			curr := queue[0]
			queue = queue[1:]

			distancesFromShelters[curr.pos[0]][curr.pos[1]] = curr.distance

			for _, nextStep := range [4][2]int{
				{curr.pos[0] - 1, curr.pos[1]},
				{curr.pos[0] + 1, curr.pos[1]},
				{curr.pos[0], curr.pos[1] - 1},
				{curr.pos[0], curr.pos[1] + 1},
			} {
				nextR, nextC := nextStep[0], nextStep[1]
				if grid[nextR][nextC] == CRYSTAL || distancesFromShelters[nextR][nextC] <= curr.distance {
					continue
				}

				queue = append(queue, distanceQueueItem{nextStep, curr.distance + 1})
			}
		}
	}

	return distancesFromShelters
}

func main() {
	start := time.Now()
	task1()
	fmt.Printf("Done in %v\n", time.Since(start))
}
