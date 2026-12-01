package main

import (
	"bufio"
	"log"
	"os"
	"path"
	"slices"
	"strconv"
	"time"
)

var inputPath = path.Join("inputs", "day01", "input.txt")

func task1() {
	file, err := os.Open(inputPath)
	if err != nil {
		log.Panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	counts := make(map[int]uint)
	for scanner.Scan() {
		line := scanner.Text()
		id, err := strconv.Atoi(line)
		if err != nil {
			log.Panicf("Unexpected line: %v", line)
		}

		if val, ok := counts[id]; ok {
			counts[id] = val + 1
		} else {
			counts[id] = 1
		}
	}
	if err := scanner.Err(); err != nil {
		log.Panic(err)
	}

	maxIds := []int{}
	for idx := len(maxIds); idx < 3; idx = len(maxIds) {
		maxCount := uint(0)
		maxIds = append(maxIds, -1)
		for id, count := range counts {
			if slices.Contains(maxIds, id) {
				continue
			}

			if count > maxCount {
				maxIds[idx] = id
				maxCount = count
			}
		}
	}

	result := 1
	for _, id := range maxIds {
		result *= id
	}

	log.Println(result)
}

func main() {
	start := time.Now()
	task1()
	log.Printf("Done in %v\n", time.Since(start))
}
