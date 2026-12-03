package main

import (
	"bufio"
	"log"
	"os"
	"path"
	"time"
)

var inputPath = path.Join("inputs", "day03", "input.txt")

func task1() {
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
	for i, treeRow := range treeGrid {
		for j := range treeRow {
			maxPossibleWidth := min(len(treeRow)-j, len(treeGrid)-i)
			for width := 1; width < maxPossibleWidth; width++ {
				if treeGrid[i][j] && treeGrid[i][j+width] && treeGrid[i+width][j] && treeGrid[i+width][j+width] {
					result += 1
				}
			}
		}
	}

	log.Println(result)
}

func main() {
	start := time.Now()
	task1()
	log.Printf("Done in %v\n", time.Since(start))
}
