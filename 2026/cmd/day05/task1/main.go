package main

import (
	"log"
	"os"
	"path"
	"strconv"
	"strings"
	"time"
)

var inputPath = path.Join("inputs", "day05", "input.txt")

func task1() {
	input, err := os.ReadFile(inputPath)
	if err != nil {
		log.Panic(err)
	}
	inputString := string(input)
	buttons := strings.Fields(inputString)
	for i, button := range buttons {
		buttons[i] = button[1 : len(button)-1]
	}
	visitedValues := map[int]bool{0: true}
	dfsInstructions(buttons, visitedValues, []string{})

	result := 0
	for value := range visitedValues {
		result += value
	}

	log.Println(result)
}

func main() {
	start := time.Now()
	task1()
	log.Printf("Done in %v\n", time.Since(start))
}

func dfsInstructions(buttons []string, visitedValues map[int]bool, currInstructions []string) {
	for _, button := range buttons {
		currInstructions = append(currInstructions, button)
		value := calculateValueForInstructions(currInstructions)

		visitedValues[value] = true

		if len(currInstructions) < 3 {
			dfsInstructions(buttons, visitedValues, currInstructions)
		}

		currInstructions = currInstructions[:len(currInstructions)-1]
	}
}

func calculateValueForInstructions(instructions []string) int {
	result := 0
	for _, instruction := range instructions {
		if instruction == "bksp" {
			result /= 10
			continue
		}
		if instruction == "oct" {
			tmp := result
			result = 0
			for i := 1; tmp > 0; i *= 10 {
				result += (i * (tmp % 8))
				tmp /= 8
			}
			continue
		}
		if a, ok := strings.CutPrefix(instruction, "*"); ok {
			num, err := strconv.Atoi(a)
			if err != nil {
				log.Panic(err)
			}
			result *= num
			continue
		}
		if a, ok := strings.CutPrefix(instruction, "/"); ok {
			num, err := strconv.Atoi(a)
			if err != nil {
				log.Panic(err)
			}
			result /= num
			continue
		}
		if sections := strings.Split(instruction, "->"); len(sections) == 2 {
			var err error
			result, err = strconv.Atoi(strings.ReplaceAll(strconv.Itoa(result), sections[0], sections[1]))
			if err != nil {
				log.Panic(err)
			}
			continue
		}
		num, err := strconv.Atoi(instruction)
		if err != nil {
			log.Panic(err)
		}
		result = result*10 + num
	}
	return result
}
