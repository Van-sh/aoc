package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"path"
	"slices"
	"strconv"
	"time"
)

var inputPath = path.Join("inputs", "day01", "input.txt")

func task2() {
	file, err := os.Open(inputPath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	counts := make(map[int]uint)
	for scanner.Scan() {
		line := scanner.Text()
		id, err := strconv.Atoi(line)
		if err != nil {
			panic(fmt.Sprintf("Unexpected line: %v", line))
		}

		if val, ok := counts[id]; ok {
			counts[id] = val + 1
		} else {
			counts[id] = 1
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	minIds := []int{}
	for idx := len(minIds); idx < 3; idx = len(minIds) {
		minCount := uint(math.MaxUint)
		minIds = append(minIds, -1)
		for id, count := range counts {
			if slices.Contains(minIds, id) {
				continue
			}

			if count < minCount {
				minIds[idx] = id
				minCount = count
			}
		}
	}

	result := 1
	for _, id := range minIds {
		result *= id
	}

	fmt.Println(result)
}

func main() {
	start := time.Now()
	task2()
	fmt.Printf("Done in %v\n", time.Since(start))
}
