package main

import (
	"bufio"
	"fmt"
	"os"
	"path"
	"strconv"
	"strings"
	"time"
)

var inputPath = path.Join("inputs", "day11", "input.txt")

const TARGET = 2026

func task1() {
	file, err := os.Open(inputPath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	acc := TARGET
	for scanner.Scan() {
		line := scanner.Text()
		segments := strings.Split(strings.TrimPrefix(line, "acc = "), " if ")
		if len(segments) == 2 {
			cond := segments[1]
			checkAmount, err := strconv.Atoi(cond[6:])
			if err != nil {
				panic(err)
			}
			checkResult := false
			switch cond[4:5] {
			case "<":
				checkResult = acc < checkAmount
			case ">":
				checkResult = acc > checkAmount
			}
			if !checkResult {
				continue
			}
		}
		stmt := segments[0]

		if amountString, ok := strings.CutPrefix(stmt, "acc + "); ok {
			amount, err := strconv.Atoi(amountString)
			if err != nil {
				panic(err)
			}
			acc += amount
		} else {
			amountString, ok = strings.CutSuffix(stmt, " - acc")
			amount, err := strconv.Atoi(amountString)
			if err != nil {
				panic(err)
			}
			acc = amount - acc
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println(acc)
}

func main() {
	start := time.Now()
	task1()
	fmt.Printf("Done in %v\n", time.Since(start))
}
