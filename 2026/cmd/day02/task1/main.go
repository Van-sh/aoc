package main

import (
	"bytes"
	"log"
	"os"
	"path"
	"time"
)

var inputPath = path.Join("inputs", "day02", "input.txt")

var distances = initDistances()

func task1() {
	input, err := os.ReadFile(inputPath)
	if err != nil {
		log.Panic(err)
	}
	input = bytes.TrimSpace(input)

	result := 0
	currentColor := byte('r')
	for _, color := range input {
		result += distances[currentColor][color]
		currentColor = color
	}
	log.Println(result)
}

func main() {
	start := time.Now()
	task1()
	log.Printf("Done in %v\n", time.Since(start))
}

func initDistances() map[byte]map[byte]int {
	waypointsPattern := [...]byte{'r', 'o', 'y', 'g', 'b', 'v'}
	waypointCount := len(waypointsPattern)
	dist := make(map[byte]map[byte]int, waypointCount)

	for i, color := range waypointsPattern {
		dist[color] = map[byte]int{color: waypointCount}

		for j := 1; j < waypointCount; j++ {
			dist[color][waypointsPattern[(i+j)%waypointCount]] = j
		}
	}
	return dist
}
