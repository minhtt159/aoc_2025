package main

import (
	"bufio"
	"log"
	"os"
)

var (
	// all adjacent positions including diagonals
	x = []int{-1, -1, -1, 0, 0, 1, 1, 1}
	y = []int{-1, 0, 1, -1, 1, -1, 0, 1}
)

type pair struct {
	x int
	y int
}

func readinput(filename string) []string {
	res := []string{}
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
		res = append(res, s)
	}
	return res
}

func removeAll(a []string) (int, []string) {
	res := 0
	newMap := make([]string, len(a))
	copy(newMap, a)
	markRemoved := []pair{}

	for i := range a {
		// println(a[i])
		for j := range len(a[i]) {
			if a[i][j] != '@' {
				continue
			}
			surround := 0
			for k := range len(x) {
				newX := j + x[k]
				newY := i + y[k]
				if newY >= 0 && newY < len(a) && newX >= 0 && newX < len(a[i]) {
					if a[newY][newX] == '@' {
						surround++
					}
				}
			}
			if surround < 4 {
				markRemoved = append(markRemoved, pair{x: j, y: i})
				res++
				// println("found at:", i, j, surround)
			}
		}
	}

	for _, p := range markRemoved {
		newMap[p.y] = newMap[p.y][:p.x] + "." + newMap[p.y][p.x+1:]
	}

	return res, newMap
}

func main() {
	// a := readinput("04.txt")
	a := readinput("input.txt")
	res := 0

	for {
		thisTurn := 0
		thisTurn, a = removeAll(a)
		if thisTurn == 0 {
			break
		}
		res += thisTurn
	}
	println("result:", res)
}
