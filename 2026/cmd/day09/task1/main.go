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
	EMPTY      = '.'
	BLOCKED    = '#'
	UP_DOWN    = '|'
	LEFT_RIGHT = '-'
	UP_LEFT    = 'J'
	UP_RIGHT   = 'L'
	DOWN_LEFT  = '7'
	DOWN_RIGHT = 'F'
)

const (
	POSITION_FACTOR_ROW = 1
	POSITION_FACTOR_COL = 1_000
)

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

	for didUpdate := true; didUpdate; {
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

func timeCost(cell byte, row, col int) int {
	return timeRequiredToPrint[cell] * (1 + (row * POSITION_FACTOR_ROW) + (col * POSITION_FACTOR_COL))
}

func main() {
	start := time.Now()
	task1()
	fmt.Printf("Done in %v\n", time.Since(start))
}
