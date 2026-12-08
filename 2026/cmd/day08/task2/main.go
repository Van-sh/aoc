package main

import (
	"fmt"
	"math"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
)

var inputPath = path.Join("inputs", "day08", "input.txt")

const SECURITY_CHANGES = 100000000000000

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
	n := int(math.Sqrt(float64(2 * (passwordStart + passwordLength))))

	builder := strings.Builder{}
	builder.Grow(2 * n)
	builder.WriteString(seed)

	for i := 0; builder.Len() < 2*n; i++ {
		toAdd := []rune(builder.String()[i : i+i+1])
		slices.Reverse(toAdd)
		builder.WriteString(string(toAdd))
	}

	start := n + n + 2 + (len(seed) + n*(n+1)/2 - passwordStart)
	end := n + n + 2 + (len(seed) + n*(n+1)/2 - passwordStart - passwordLength)
	tmp := []rune(builder.String()[end:start])
	slices.Reverse(tmp)
	result := string(tmp)
	
	fmt.Println(result)
}

func main() {
	start := time.Now()
	task2()
	fmt.Printf("Done in %v\n", time.Since(start))
}
