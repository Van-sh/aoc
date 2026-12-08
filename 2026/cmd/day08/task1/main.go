package main

import (
	"fmt"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
)

var inputPath = path.Join("inputs", "day08", "input.txt")

func task1() {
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

	builder := strings.Builder{}
	builder.Grow(passwordStart + passwordLength)
	builder.WriteString(seed)

	for i := 0; builder.Len() < passwordStart+passwordLength; i++ {
		toAdd := []rune(builder.String()[i : i+i+1])
		slices.Reverse(toAdd)
		builder.WriteString(string(toAdd))
	}

	result := builder.String()[passwordStart-1 : passwordStart+passwordLength-1]
	fmt.Println(result)
}

func main() {
	start := time.Now()
	task1()
	fmt.Printf("Done in %v\n", time.Since(start))
}
