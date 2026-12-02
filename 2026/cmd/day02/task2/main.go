package main

import (
	"bytes"
	"log"
	"os"
	"path"
	"time"
)

var inputPath = path.Join("inputs", "day02", "input.txt")

func task2() {
	input, err := os.ReadFile(inputPath)
	if err != nil {
		log.Panic(err)
	}
	input = bytes.TrimSpace(input)

	waypointsPattern := [...]byte{'r', 'o', 'y', 'g', 'b', 'v'}
	waypointCount := len(waypointsPattern)

	colorCounts := make(map[byte]int)
	for _, color := range input {
		if val, ok := colorCounts[color]; ok {
			colorCounts[color] = val + 1
		} else {
			colorCounts[color] = 1
		}
	}

	result := waypointCount * colorCounts[byte('r')]

	skip := 0
	for i := waypointCount - 1; i > 0; i-- {
		count, ok := colorCounts[waypointsPattern[i]]
		if !ok {
			skip += 1
			continue
		}
		result += waypointCount - 1 - skip + waypointCount*(count-1)
		skip = 0
	}

	log.Println(result)
}

func main() {
	start := time.Now()
	task2()
	log.Printf("Done in %v\n", time.Since(start))
}
