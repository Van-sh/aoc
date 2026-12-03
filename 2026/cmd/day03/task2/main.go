package main

import (
	"bufio"
	"log"
	"os"
	"path"
	"time"
)

var inputPath = path.Join("inputs", "day03", "input.txt")

func task2() {
	file, err := os.Open(inputPath)
	if err != nil {
		log.Panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	treeGrid := [][]bool{}
	for scanner.Scan() {
		line := scanner.Text()
		treeRow := []bool{}

		for _, ch := range line {
			treeRow = append(treeRow, ch == '#')
		}
		treeGrid = append(treeGrid, treeRow)
	}
	if err := scanner.Err(); err != nil {
		log.Panic(err)
	}

	result := 0
	gridSize := len(treeGrid)
	for i, treeRow := range treeGrid {
		for j := range treeRow {
			for widthX := 1; widthX < gridSize-j; widthX++ {
				for widthY := 0; widthY < gridSize-i; widthY++ {
					y1, x1 := i, j
					y2, x2 := i+widthY, j+widthX
					y3, x3 := i+widthX, j-widthY
					y4, x4 := i+widthY+widthX, j+widthX-widthY

					if (0 <= x2 && x2 < gridSize && 0 <= x3 && x3 < gridSize && 0 <= x4 && x4 < gridSize) &&
						(0 <= y2 && y2 < gridSize && 0 <= y3 && y3 < gridSize && 0 <= y4 && y4 < gridSize) &&
						(treeGrid[y1][x1] && treeGrid[y2][x2] && treeGrid[y3][x3] && treeGrid[y4][x4]) {
						result += 1
					}
				}
			}
		}
	}

	log.Println(result)
}

func main() {
	start := time.Now()
	task2()
	log.Printf("Done in %v\n", time.Since(start))
}
