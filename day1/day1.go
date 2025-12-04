package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"unicode/utf8"
)

func CalculateRunningSumAtZero(filepath string) (int, error) {
	f, err := os.Open(filepath)
	if err != nil {
		return -1, err
	}
	defer f.Close()
	runningSum := 50
	runningSumAtZeroCount := 0
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		oldPosition := runningSum
		if utf8.RuneCountInString(scanner.Text()) == 0 {
			continue
		}
		rotation, revs, err := ParseRotation(scanner.Text())
		if err != nil {
			return -1, err
		}
		runningSum += rotation
		if runningSum < 0 {
			if oldPosition > 0 {
				revs += 1
			}
			runningSum += 100
		}
		if runningSum > 100 {
			revs += 1
			runningSum = runningSum % 100
		} else if runningSum == 100 {
			runningSum = 0
		}
		fmt.Println("Current rotation:", rotation, "Running sum:", runningSum)
		if runningSum == 0 {
			// fmt.Println("Returned to starting orientation!")
			runningSumAtZeroCount++
		}
		runningSumAtZeroCount += revs
	}
	if err := scanner.Err(); err != nil {
		return -1, err
	}
	// fmt.Println("Read", len(lines), "lines")
	return runningSumAtZeroCount, nil
}

func ParseRotation(s string) (int, int, error) {
	val, _ := strconv.Atoi(s[1:])
	modded, rotations := val%100, val/100
	N := modded
	if s[0] == 'L' {
		N = -modded
	}
	return N, rotations, nil
}

func main() {
	path := "day1_input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	numLines, err := CalculateRunningSumAtZero(path)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Running-sum at zero count:", numLines)
}
