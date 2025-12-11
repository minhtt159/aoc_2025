package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
)

func readinput(filename string) map[string][]string {
	res := map[string][]string{}
	r := regexp.MustCompile(`(.*):( .*)+`)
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
		parsed := r.FindStringSubmatch(s)
		id := parsed[1]
		connections := strings.Split(parsed[2], " ")
		res[id] = connections
	}
	return res
}

type pair struct {
	a, b string
}

var (
	globalMap map[string][]string
	memory    map[pair]int
)

func getRouteFrom(p pair) int {
	memory[pair{p.a, p.a}] = 1
	if val, ok := memory[p]; ok {
		return val
	}
	res := 0
	for _, conn := range globalMap[p.a] {
		res += getRouteFrom(pair{conn, p.b})
	}
	memory[pair{p.a, p.b}] = res
	return res
}

func main() {
	memory = make(map[pair]int)
	globalMap = readinput("11_part1.txt")
	// globalMap = readinput("input.txt")
	fmt.Printf("Part 1: %d\n", getRouteFrom(pair{"you", "out"}))

	memory = make(map[pair]int)
	globalMap = readinput("11_part2.txt")
	// globalMap = readinput("input.txt")

	// Part 2
	// R("svr", "fft") x R("fft", "dac") X R("dac","out")
	R11 := getRouteFrom(pair{"svr", "fft"})
	R12 := getRouteFrom(pair{"fft", "dac"})
	R13 := getRouteFrom(pair{"dac", "out"})
	fmt.Printf("R11: %d, R12: %d, R13: %d\n", R11, R12, R13)
	// R("svr", "dac") x R("dac", "fft") X R("fft","out")
	R21 := getRouteFrom(pair{"svr", "dac"})
	R22 := getRouteFrom(pair{"dac", "fft"})
	R23 := getRouteFrom(pair{"fft", "out"})
	fmt.Printf("R21: %d, R22: %d, R23: %d\n", R21, R22, R23)

	println(R11*R12*R13 + R21*R22*R23)
}
