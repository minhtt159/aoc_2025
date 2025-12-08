package main

import (
	"bufio"
	"log"
	"os"
	"strings"
)

type pos struct {
	x, y int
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

func countSplit(grid []string, c int) int {
	beams := map[pos]bool{{c, 0}: true}
	res := 0
	for len(beams) > 0 {
		newBeams := make(map[pos]bool)
		for b := range beams {
			newX := b.x
			newY := b.y + 1
			if newX < 0 || newX >= len(grid[0]) || newY < 0 || newY >= len(grid) {
				continue // out of bounds
			}
			if grid[newY][newX] == '^' {
				res++
				leftBeam := pos{newX - 1, newY}
				rightBeam := pos{newX + 1, newY}
				if _, ok := newBeams[leftBeam]; !ok && newX-1 >= 0 {
					newBeams[leftBeam] = true
				}
				if _, ok := newBeams[rightBeam]; !ok && newX+1 < len(grid[0]) {
					newBeams[rightBeam] = true
				}
			} else {
				newBeams[pos{newX, newY}] = true
			}
		}
		beams = newBeams
	}
	return res
}

func countTimelines(grid []string, c int) int {
	memo := make(map[pos]int)
	var ways func(p pos) int // recursive function
	ways = func(p pos) int {
		if p.x < 0 || p.x >= len(grid[0]) || p.y < 0 || p.y >= len(grid) {
			return 1 // out of bounds
		}
		if v, ok := memo[p]; ok {
			return v // already computed
		}
		newX := p.x
		newY := p.y + 1
		if newX < 0 || newX >= len(grid[0]) || newY < 0 || newY >= len(grid) {
			return 1 // out of bounds
		}
		res := 0
		if grid[newY][newX] != '^' {
			res = ways(pos{newX, newY}) // continue down
		} else {
			leftBeam := pos{newX - 1, newY}
			if newX-1 >= 0 {
				res += ways(leftBeam)
			} else {
				res++
			}
			rightBeam := pos{newX + 1, newY}
			if newX+1 < len(grid[0]) {
				res += ways(rightBeam)
			} else {
				res++
			}
		}
		memo[p] = res
		return res
	}
	return ways(pos{c, 0})
}

func main() {
	// a := readinput("07.txt")
	a := readinput("input.txt")

	// start pos
	s := strings.Index(a[0], "S")
	println("part 1:", countSplit(a, s))
	println("part 2:", countTimelines(a, s))
}
