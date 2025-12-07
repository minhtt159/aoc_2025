package main

import (
	"bufio"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func solve1(filename string) int {
	numMap := [][]string{}
	r := regexp.MustCompile(`\d+|\*|\+`)
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			panic(err)
		}
	}()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		s := scanner.Text()
		parsed := r.FindAllString(s, -1)
		numMap = append(numMap, parsed)
	}
	res := 0
	for col := range len(numMap[0]) {
		m := numMap[len(numMap)-1][col]
		colVal := 0
		for row := 0; row < len(numMap)-1; row++ {
			pod, _ := strconv.Atoi(numMap[row][col])
			if m == "+" {
				colVal += pod
			} else if m == "*" && colVal == 0 {
				colVal = pod
			} else {
				colVal *= pod
			}
		}
		res += colVal
	}
	println(res)
	return res
}

var (
	lastOp  byte
	currSum int
)

func solve2(filename string) int {
	resMap := []string{}
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			panic(err)
		}
	}()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		s := scanner.Text()
		resMap = append(resMap, s)
	}
	res := 0
	for col := range len(resMap[0]) {
		op := resMap[len(resMap)-1][col]
		if op == ' ' {
			op = lastOp
		} else {
			lastOp = op
		}
		nums := ""
		for row := 0; row < len(resMap)-1; row++ {
			nums += string(resMap[row][col])
		}
		numsInt, err := strconv.Atoi(strings.Trim(nums, " "))
		if err != nil {
			// println("error converting `", nums, "`")
			res += currSum
			// println("col result:", currSum)
			lastOp = ' '
			currSum = 0
			continue
		}
		// println(nums, numsInt, "op:", string(op))
		if op == '+' {
			currSum += numsInt
		} else if op == '*' && currSum == 0 {
			currSum = numsInt
		} else {
			currSum *= numsInt
		}
	}
	println(res + currSum)
	return res
}

func main() {
	// filename := "06.txt"
	filename := "input.txt"
	// solve1(filename)
	solve2(filename)
}
