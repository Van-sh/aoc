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
	buttons := []instruction{}
	for button := range strings.FieldsSeq(inputString) {
		button = button[1 : len(button)-1]
		if button == "bksp" {
			buttons = append(buttons, &backspace{})
			continue
		}
		if button == "oct" {
			buttons = append(buttons, &octal{})
			continue
		}
		if a, ok := strings.CutPrefix(button, "*"); ok {
			num, err := strconv.Atoi(a)
			if err != nil {
				log.Panic(err)
			}
			buttons = append(buttons, &multiply{num})
			continue
		}
		if a, ok := strings.CutPrefix(button, "/"); ok {
			num, err := strconv.Atoi(a)
			if err != nil {
				log.Panic(err)
			}
			buttons = append(buttons, &divide{num})
			continue
		}
		if sections := strings.Split(button, "->"); len(sections) == 2 {
			from, err := strconv.Atoi(sections[0])
			if err != nil {
				log.Panic(err)
			}
			to, err := strconv.Atoi(sections[1])
			if err != nil {
				log.Panic(err)
			}
			buttons = append(buttons, &replace{from, to})
			continue
		}
		num, err := strconv.Atoi(button)
		if err != nil {
			log.Panic(err)
		}
		buttons = append(buttons, &appendDigit{num})
	}

	visitedValues := map[int]bool{0: true}

	dfsInstructions(buttons, visitedValues, []instruction{})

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

func dfsInstructions(buttons []instruction, visitedValues map[int]bool, currInstructions []instruction) {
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

type instruction interface {
	compute(int) int
}

func calculateValueForInstructions(instructions []instruction) int {
	result := 0
	for _, instruction := range instructions {
		result = instruction.compute(result)
	}
	return result
}

type appendDigit struct {
	num int
}

func (a *appendDigit) compute(num int) int {
	return 10*num + a.num
}

type multiply struct {
	num int
}

func (m *multiply) compute(num int) int {
	return num * m.num
}

type divide struct {
	num int
}

func (m *divide) compute(num int) int {
	return num / m.num
}

type replace struct {
	from int
	to   int
}

func (r *replace) compute(num int) int {
	if num == 0 && r.from == 0 {
		return r.to
	}

	tmp := num
	num = 0
	for i := 1; tmp > 0; i *= 10 {
		digit := tmp % 10
		if digit == r.from {
			digit = r.to
		}
		num += (i * digit)
		tmp /= 10
	}
	return num
}

type backspace struct{}

func (_ *backspace) compute(num int) int {
	return num / 10
}

type octal struct{}

func (_ *octal) compute(num int) int {
	tmp := num
	num = 0
	for i := 1; tmp > 0; i *= 10 {
		num += (i * (tmp % 8))
		tmp /= 8
	}
	return num
}
