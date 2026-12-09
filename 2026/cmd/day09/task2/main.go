package main

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"slices"
	"time"
)

var inputPath = path.Join("inputs", "day09", "input.txt")

const (
	EMPTY      = byte('.')
	BLOCKED    = byte('#')
	UP_DOWN    = byte('|')
	LEFT_RIGHT = byte('-')
	UP_LEFT    = byte('J')
	UP_RIGHT   = byte('L')
	DOWN_LEFT  = byte('7')
	DOWN_RIGHT = byte('F')
)

const (
	POSITION_FACTOR_ROW = 1
	POSITION_FACTOR_COL = 1_000
)

var (
	UP    = [...]int{-1, 0}
	DOWN  = [...]int{1, 0}
	LEFT  = [...]int{0, -1}
	RIGHT = [...]int{0, 1}
)

var START_POS = [...]int{0, 0}

var timeRequiredToPrint = map[byte]int{
	UP_DOWN:    2,
	LEFT_RIGHT: 3,
	DOWN_RIGHT: 5,
	DOWN_LEFT:  7,
	UP_RIGHT:   11,
	UP_LEFT:    13,
}

func task1() {
	input, err := os.ReadFile(inputPath)
	if err != nil {
		panic(err)
	}
	input = bytes.TrimSpace(input)

	grid := [][]byte{}
	for line := range bytes.SplitSeq(input, []byte{'\n'}) {
		row := []byte{}
		for _, node := range line {
			row = append(row, node)
		}
		grid = append(grid, row)
	}

	rowSize := len(grid)
	colSize := len(grid[0])

	grid[0][0] = DOWN_RIGHT
	grid[0][colSize-1] = DOWN_LEFT
	grid[rowSize-1][0] = UP_RIGHT
	grid[rowSize-1][colSize-1] = UP_LEFT

	i := -1
	for didUpdate := true; didUpdate; {
		i++
		didUpdate = false
		for r, row := range grid {
			for c, cell := range row {
				if cell != EMPTY {
					continue
				}

				connectedUp, connectedDown, connectedLeft, connectedRight := false, false, false, false
				if r > 0 && forcesDown(grid[r-1][c]) {
					connectedUp = true
				}
				if r < rowSize-1 && forcesUp(grid[r+1][c]) {
					connectedDown = true
				}
				if c > 0 && forcesRight(grid[r][c-1]) {
					connectedLeft = true
				}
				if c < colSize-1 && forcesLeft(grid[r][c+1]) {
					connectedRight = true
				}

				replacement := byte(EMPTY)
				switch {
				case connectedUp && connectedDown:
					replacement = UP_DOWN
				case connectedLeft && connectedRight:
					replacement = LEFT_RIGHT
				case connectedDown && connectedRight:
					replacement = DOWN_RIGHT
				case connectedDown && connectedLeft:
					replacement = DOWN_LEFT
				case connectedUp && connectedRight:
					replacement = UP_RIGHT
				case connectedUp && connectedLeft:
					replacement = UP_LEFT
				}

				if replacement != EMPTY {
					didUpdate = true

					grid[r][c] = replacement
					continue
				}

				blockedUp, blockedDown, blockedLeft, blockedRight := false, false, false, false
				if r == 0 || blocksDown(grid[r-1][c]) {
					blockedUp = true
				}
				if r == rowSize-1 || blocksUp(grid[r+1][c]) {
					blockedDown = true
				}
				if c == 0 || blocksRight(grid[r][c-1]) {
					blockedLeft = true
				}
				if c == colSize-1 || blocksLeft(grid[r][c+1]) {
					blockedRight = true
				}

				switch {
				case blockedUp && blockedDown:
					replacement = LEFT_RIGHT
				case blockedLeft && blockedRight:
					replacement = UP_DOWN
				case blockedDown && blockedRight:
					replacement = UP_LEFT
				case blockedDown && blockedLeft:
					replacement = UP_RIGHT
				case blockedUp && blockedRight:
					replacement = DOWN_LEFT
				case blockedUp && blockedLeft:
					replacement = DOWN_RIGHT
				}

				if replacement != EMPTY {
					didUpdate = true

					grid[r][c] = replacement
					continue
				}

				if !(connectedUp || connectedDown || connectedLeft || connectedRight) ||
					!(blockedUp || blockedDown || blockedLeft || blockedRight) {
					continue
				}

				connectedNode := [2]int{r, c}
				switch {
				case connectedUp:
					connectedNode[0] -= 1
				case connectedDown:
					connectedNode[0] += 1
				case connectedLeft:
					connectedNode[1] -= 1
				case connectedRight:
					connectedNode[1] += 1
				}

				cutoffs := traverse(grid, connectedNode)

				cutoff := [2]int{}
				for _, cut := range cutoffs {
					if cut != [...]int{r, c} {
						cutoff = cut
						break
					}
				}

				isCutoffANeighbour := false
				for _, dir := range [...][2]int{UP, DOWN, LEFT, RIGHT} {
					checkR, checkC := r+dir[0], c+dir[1]
					checkPos := [...]int{checkR, checkC}

					if checkR < 0 || checkR >= len(grid) || checkC < 0 || checkC >= len(grid[0]) ||
						checkPos == connectedNode || grid[checkR][checkC] == BLOCKED {
						continue
					}

					if checkPos == cutoff {
						isCutoffANeighbour = true
						break
					}
				}

				if !isCutoffANeighbour {
					continue
				}

				blockedDirections := map[[2]int]bool{{cutoff[0] - r, cutoff[1] - c}: true}
				switch {
				case blockedUp:
					blockedDirections[UP] = true
				case blockedDown:
					blockedDirections[DOWN] = true
				case blockedLeft:
					blockedDirections[LEFT] = true
				case blockedRight:
					blockedDirections[RIGHT] = true
				}

				switch {
				case mapHasKey(blockedDirections, UP) && mapHasKey(blockedDirections, DOWN):
					replacement = LEFT_RIGHT
				case mapHasKey(blockedDirections, LEFT) && mapHasKey(blockedDirections, RIGHT):
					replacement = UP_DOWN
				case mapHasKey(blockedDirections, UP) && mapHasKey(blockedDirections, LEFT):
					replacement = DOWN_RIGHT
				case mapHasKey(blockedDirections, UP) && mapHasKey(blockedDirections, RIGHT):
					replacement = DOWN_LEFT
				case mapHasKey(blockedDirections, DOWN) && mapHasKey(blockedDirections, LEFT):
					replacement = UP_RIGHT
				case mapHasKey(blockedDirections, DOWN) && mapHasKey(blockedDirections, RIGHT):
					replacement = UP_LEFT
				}

				if replacement != EMPTY {
					didUpdate = true

					grid[r][c] = replacement
					continue
				}
			}
		}
	}

	result := 0
	for r, row := range grid {
		for c, cell := range row {
			result += timeCost(cell, r, c)
		}
	}

	fmt.Println(result)
}

func traverse(grid [][]byte, start [2]int) [2][2]int {
	directions := allowedDirections(grid[start[0]][start[1]])

	cutoffs := [2][2]int{}
	for i, dir := range directions {

		prev, curr := [...]int{start[0], start[1]}, [...]int{start[0] + dir[0], start[1] + dir[1]}

		for curr != start {
			currNode := grid[curr[0]][curr[1]]
			if currNode == EMPTY {
				cutoffs[i] = curr
				break
			}
			for _, dir := range allowedDirections(currNode) {
				next := [...]int{curr[0] + dir[0], curr[1] + dir[1]}
				if prev == next {
					continue
				}

				prev, curr = curr, next
				break
			}
		}
	}

	return cutoffs
}

func mapHasKey[K comparable, V any](m map[K]V, key K) bool {
	_, ok := m[key]
	return ok
}

func forcesUp(node byte) bool {
	return slices.Contains([]byte{UP_DOWN, UP_LEFT, UP_RIGHT}, node)
}
func forcesDown(node byte) bool {
	return slices.Contains([]byte{UP_DOWN, DOWN_LEFT, DOWN_RIGHT}, node)
}
func forcesLeft(node byte) bool {
	return slices.Contains([]byte{LEFT_RIGHT, UP_LEFT, DOWN_LEFT}, node)
}
func forcesRight(node byte) bool {
	return slices.Contains([]byte{LEFT_RIGHT, UP_RIGHT, DOWN_RIGHT}, node)
}

func blocksUp(node byte) bool {
	return slices.Contains([]byte{BLOCKED, LEFT_RIGHT, DOWN_LEFT, DOWN_RIGHT}, node)
}
func blocksDown(node byte) bool {
	return slices.Contains([]byte{BLOCKED, LEFT_RIGHT, UP_LEFT, UP_RIGHT}, node)
}
func blocksLeft(node byte) bool {
	return slices.Contains([]byte{BLOCKED, UP_DOWN, UP_RIGHT, DOWN_RIGHT}, node)
}
func blocksRight(node byte) bool {
	return slices.Contains([]byte{BLOCKED, UP_DOWN, UP_LEFT, DOWN_LEFT}, node)
}

func allowedDirections(node byte) [2][2]int {
	switch node {
	case UP_DOWN:
		return [2][2]int{UP, DOWN}
	case LEFT_RIGHT:
		return [2][2]int{LEFT, RIGHT}
	case UP_LEFT:
		return [2][2]int{UP, LEFT}
	case UP_RIGHT:
		return [2][2]int{UP, RIGHT}
	case DOWN_LEFT:
		return [2][2]int{DOWN, LEFT}
	case DOWN_RIGHT:
		return [2][2]int{DOWN, RIGHT}
	default:
		panic(fmt.Errorf("Unrecognized node: %v", string(node)))
	}
}

func timeCost(cell byte, row, col int) int {
	return timeRequiredToPrint[cell] * (1 + (row * POSITION_FACTOR_ROW) + (col * POSITION_FACTOR_COL))
}

func main() {
	start := time.Now()
	task1()
	fmt.Printf("Done in %v\n", time.Since(start))
}
