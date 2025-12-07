package main

import (
	"bufio"
	"log"
	"os"
	"regexp"
	"strconv"
)

type line struct {
	s string
	i []int
}

func readinput(filename string) []line {
	res := []line{}
	r := regexp.MustCompile(`(\d)`)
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
		arr := r.FindAllString(s, -1)
		out := []int{}
		for i := range arr {
			intI, _ := strconv.Atoi(arr[i])
			out = append(out, intI)
			print(arr[i], " ")
		}
		println()
		res = append(res, line{s: s, i: out})
	}
	return res
}

func main() {
	// a := readinput("03.txt")
	a := readinput("input.txt")
	length := 12
	sum := 0
	for _, line := range a {
		res := ""
		s := line.s
		iArr := line.i
		startMax := 0
		for i := length - 1; i >= 0; i-- {
			localJ := startMax
			localMax := 0
			for j := localJ; j < len(s)-i; j++ {
				if iArr[j] > localMax {
					localMax = iArr[j]
					localJ = j
				}
			}
			startMax = localJ + 1
			res += s[localJ : localJ+1]
			println(res)
		}

		resLine, _ := strconv.Atoi(res)
		sum += resLine
	}
	println(sum)
}
