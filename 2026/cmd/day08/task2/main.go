package main

import (
	"fmt"
	"math"
	"os"
	"path"
	"strconv"
	"strings"
	"time"
)

var inputPath = path.Join("inputs", "day08", "input.txt")

const SECURITY_CHANGES = 100_000_000_000_000

func task2() {
	input, err := os.ReadFile(inputPath)
	if err != nil {
		panic(err)
	}
	inputSegments := strings.Split(strings.ToLower(string(input)), "\n")

	seed, ok := strings.CutPrefix(inputSegments[0], "seed: ")
	if !ok {
		panic(fmt.Errorf("Seed not found: %v", inputSegments[0]))
	}
	passwordStartStr, ok := strings.CutPrefix(inputSegments[1], "password start: ")
	if !ok {
		panic(fmt.Errorf("Password Start not found: %v", inputSegments[1]))
	}
	passwordLengthStr, ok := strings.CutPrefix(inputSegments[2], "password length: ")
	if !ok {
		panic(fmt.Errorf("Password Length not found: %v", inputSegments[2]))
	}

	passwordStart, err := strconv.Atoi(passwordStartStr)
	if err != nil {
		panic(err)
	}
	passwordLength, err := strconv.Atoi(passwordLengthStr)
	if err != nil {
		panic(err)
	}

	passwordStart += SECURITY_CHANGES

	result := strings.Builder{}
	for i := passwordStart - 1; i < passwordStart+passwordLength-1; i++ {
		idx := i
		for idx > len(seed)-1 {
			distance := idx - len(seed)
			n := int((math.Sqrt(float64(8*distance+1)) - 1) / 2)

			idx = n*(n+5)/2 - distance
		}
		result.WriteString(seed[idx : idx+1])
	}

	fmt.Println(result.String())
}

func main() {
	start := time.Now()
	task2()
	fmt.Printf("Done in %v\n", time.Since(start))
}
