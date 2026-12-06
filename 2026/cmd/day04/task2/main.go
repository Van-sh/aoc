package main

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"slices"
	"time"
)

var inputPath = path.Join("inputs", "day04", "input.txt")

func task2() {
	input, err := os.ReadFile(inputPath)
	if err != nil {
		panic(err)
	}
	input = bytes.ReplaceAll(input, []byte{'\n'}, []byte{})

	result := 0
width:
	for currWidth := 1; currWidth <= len(input); currWidth++ {
		instructions := slices.Repeat([]byte{'?'}, currWidth)

		for i, ch := range input {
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
		result = currWidth
		break
	}

	fmt.Println(result)
}

func main() {
	start := time.Now()
	task2()
	fmt.Printf("Done in %v\n", time.Since(start))
}
