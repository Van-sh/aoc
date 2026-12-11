package main

import (
	"bufio"
	"fmt"
	"os"
	"path"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

var inputPath = path.Join("inputs", "day11", "input.txt")

const TARGET = 2026

func task2() {
	file, err := os.Open(inputPath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	statements := []statement{}
	for scanner.Scan() {
		line := scanner.Text()
		segments := strings.Split(strings.TrimPrefix(line, "acc = "), " if ")

		stmt := segments[0]
		var revStatement func(int) int
		if amountString, ok := strings.CutPrefix(stmt, "acc + "); ok {
			amount, err := strconv.Atoi(amountString)
			if err != nil {
				panic(err)
			}
			revStatement = func(acc int) int { return acc - amount }
		} else {
			amountString, ok = strings.CutSuffix(stmt, " - acc")
			amount, err := strconv.Atoi(amountString)
			if err != nil {
				panic(err)
			}
			revStatement = func(acc int) int { return amount - acc }
		}

		if len(segments) == 2 {
			cond := segments[1]
			var condition func(int) bool
			checkAmount, err := strconv.Atoi(cond[6:])
			if err != nil {
				panic(err)
			}
			switch cond[4:5] {
			case "<":
				condition = func(acc int) bool { return acc < checkAmount }
			case ">":
				condition = func(acc int) bool { return acc > checkAmount }
			}
			statements = append(statements, &statementWithCondition{revStatement, condition, checkAmount})
			continue
		}
		statements = append(statements, &statementWithoutCondition{revStatement})
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	accs := []intRange{{TARGET, TARGET}}
	for i, stmt := range slices.Backward(statements) {
		switch stmt := stmt.(type) {
		case *statementWithoutCondition:
			for i, acc := range accs {
				revStart := stmt.revStatement(acc.start)
				revEnd := stmt.revStatement(acc.end)
				accs[i] = intRange{min(revStart, revEnd), max(revStart, revEnd)}
			}
		case *statementWithCondition:
			newAccs := []intRange{}
			for _, acc := range accs {
				// Possibilities
				// 1. Condition is not satisfied after operation
				//   1.1. Condition was not satisfied before operation too (no operation)
				//   1.2. Condition was satisfied before operation (reverse the operation and check satisfaction, then add to accs)
				// 2. Condition is satisfied after operation
				//   2.1. Condition was not satisfied before operation (not possible)
				//   2.2. Condition was satisfied before operation too (reverse the operation and check satisfaction, then add to accs)

				// 1.1
				if toAdd, ok := getBrokenRange(acc, *stmt); ok {
					newAccs = append(newAccs, toAdd)
				}

				// x.2
				revStart := stmt.revStatement(acc.start)
				revEnd := stmt.revStatement(acc.end)
				if toAdd, ok := getAcceptedRange(intRange{min(revStart, revEnd), max(revStart, revEnd)}, *stmt); ok {
					newAccs = append(newAccs, toAdd)
				}
			}
			slices.SortFunc(newAccs, func(a, b intRange) int { return a.start - b.start })

			accs = []intRange{}
			mergedRange := newAccs[0]
			for _, rng := range newAccs {
				if mergedRange.start <= rng.start && mergedRange.end >= rng.start-1 {
					mergedRange.end = rng.end
					continue
				}
				accs = append(accs, mergedRange)
				mergedRange = rng
			}
			accs = append(accs, mergedRange)
			newAccs = nil
			runtime.GC()
		}
		fmt.Printf("end of loop %v/%v [%v]\n", len(statements)-i, len(statements), len(accs))
	}

	result := 0
	for _, rng := range accs {
		result += rng.end - rng.start + 1
	}
	fmt.Println(result)
}

func getAcceptedRange(acc intRange, stmt statementWithCondition) (intRange, bool) {
	if acc.start <= stmt.breakpoint && stmt.breakpoint <= acc.end {
		if (stmt.breakpoint != acc.start && stmt.check(acc.start)) || !stmt.check(acc.end) {
			return intRange{stmt.breakpoint, acc.end}, true
		} else {
			return intRange{acc.start, stmt.breakpoint}, true
		}
	} else if stmt.check(acc.start) { // breakpoint is not in the middle so either end works for both
		return acc, true
	}
	return intRange{}, false
}

func getBrokenRange(acc intRange, stmt statementWithCondition) (intRange, bool) {
	if acc.start <= stmt.breakpoint && stmt.breakpoint <= acc.end {
		if (stmt.breakpoint != acc.start && !stmt.check(acc.start)) || stmt.check(acc.end) {
			return intRange{acc.start, stmt.breakpoint}, true
		} else {
			return intRange{stmt.breakpoint, acc.end}, true
		}
	} else if !stmt.check(acc.start) { // breakpoint is not in the middle so either end works for both
		return acc, true
	}
	return intRange{}, false
}

type intRange struct {
	start int
	end   int
}

type statement interface {
	statement()
}

type statementWithoutCondition struct {
	revStatement func(int) int
}

func (s *statementWithoutCondition) statement() {}

type statementWithCondition struct {
	revStatement func(int) int
	check        func(int) bool
	breakpoint   int
}

func (s *statementWithCondition) statement() {}

func main() {
	start := time.Now()
	task2()
	fmt.Printf("Done in %v\n", time.Since(start))
}
