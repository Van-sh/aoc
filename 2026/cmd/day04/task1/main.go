package main

import (
	"bufio"
	"log"
	"os"
	"path"
	"slices"
	"time"
)

var inputPath = path.Join("inputs", "day04", "input.txt")

func task1() {
	file, err := os.Open(inputPath)
	if err != nil {
		log.Panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	result := 0
	for scanner.Scan() {
		line := scanner.Text()

	width:
		for currWidth := 1; currWidth <= len(line); currWidth++ {
			instructions := slices.Repeat([]rune{'?'}, currWidth)

			for i, ch := range line {
				if ch == '?' {
					continue
				}

				instructionIdx := i % currWidth
				if instructions[instructionIdx] == '?' || instructions[instructionIdx] == ch {
					instructions[instructionIdx] = ch
					continue
				}
				// continue the currWidth loop if constraints can't be satisfied
				continue width
			}
			// Constraints were satisfied so we reach the end of currWidth loop
			result += currWidth
			break
		}
	}
	if err := scanner.Err(); err != nil {
		log.Panic(err)
	}

	log.Println(result)
}

func main() {
	start := time.Now()
	task1()
	log.Printf("Done in %v\n", time.Since(start))
}
