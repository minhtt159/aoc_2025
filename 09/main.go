package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"sort"
	"strconv"
)

type pos struct {
	x, y int
}

const (
	inside = iota
	border
	outside
)

// Poor man abs
func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func readinput(filename string) []pos {
	res := []pos{}
	r := regexp.MustCompile(`(\d+),(\d+)`)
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
		x, _ := strconv.Atoi(parsed[1])
		y, _ := strconv.Atoi(parsed[2])
		res = append(res, pos{x, y})
	}
	return res
}

func main() {
	debug := true
	// a := readinput("09.txt")
	a := readinput("input.txt")

	// ref: https://stackoverflow.com/a/29532057
	// Coordinate compression
	uniqueX := make(map[int]bool)
	uniqueY := make(map[int]bool)
	for _, p := range a {
		uniqueX[p.x], uniqueY[p.y] = true, true
	}
	var sortedX, sortedY []int
	for x := range uniqueX {
		sortedX = append(sortedX, x)
	}
	for y := range uniqueY {
		sortedY = append(sortedY, y)
	}
	sort.Ints(sortedX)
	sort.Ints(sortedY)
	mapX := make(map[int]int)
	for i, x := range sortedX {
		mapX[x] = i
	}
	mapY := make(map[int]int)
	for i, y := range sortedY {
		mapY[y] = i
	}
	// Poor man grid translation
	toGrid := func(p pos) (int, int) {
		return mapX[p.x] + 1, mapY[p.y] + 1
	}

	// Init Grid
	w, h := len(sortedX)+2, len(sortedY)+2
	grid := make([][]int, h)
	for i := range grid {
		grid[i] = make([]int, w)
	}
	println("Grid initialized:", w, "x", h)
	// Draw
	for i := range len(a) {
		p1, p2 := a[i], a[(i+1)%len(a)]
		x1, y1 := toGrid(p1)
		x2, y2 := toGrid(p2)
		if x1 == x2 { // Vertical line
			start, end := min(y1, y2), max(y1, y2)
			for y := start; y <= end; y++ {
				grid[y][x1] = border
			}
		} else { // Horizontal line
			start, end := min(x1, x2), max(x1, x2)
			for x := start; x <= end; x++ {
				grid[y1][x] = border
			}
		}
	}
	println("Green tiles (border) filled")
	// BFS fill outside
	queue := []pos{{0, 0}} // trust me bro
	grid[0][0] = outside
	directions := []pos{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, d := range directions {
			nx, ny := current.x+d.x, current.y+d.y
			if nx >= 0 && nx < w && ny >= 0 && ny < h {
				if grid[ny][nx] == inside {
					grid[ny][nx] = outside
					queue = append(queue, pos{nx, ny})
				}
			}
		}
	}
	if debug {
		for y := range h {
			for x := range w {
				switch grid[y][x] {
				case outside:
					print(".")
				case border:
					print("#")
				default:
					print("X")
				}
			}
			println()
		}
	} else {
		println("Outside filled.")
	}

	// Prefix sum
	// ref: https://en.wikipedia.org/wiki/Prefix_sum
	// ref: https://leetcode.com/problems/range-sum-query-2d-immutable/description/
	// /* a b
	//    c d */
	// d = b + c - a + val(d)
	prefixSum := make([][]int, h)
	for y := range h {
		prefixSum[y] = make([]int, w)
		for x := range w {
			valid := 0
			if grid[y][x] != outside {
				valid = 1
			}
			top := 0
			if y > 0 {
				top = prefixSum[y-1][x]
			}
			left := 0
			if x > 0 {
				left = prefixSum[y][x-1]
			}
			topLeft := 0
			if x > 0 && y > 0 {
				topLeft = prefixSum[y-1][x-1]
			}
			prefixSum[y][x] = valid + top + left - topLeft
		}
	}

	getSum := func(x1, y1, x2, y2 int) int {
		res := prefixSum[y2][x2]
		if y1 > 0 {
			res -= prefixSum[y1-1][x2]
		}
		if x1 > 0 {
			res -= prefixSum[y2][x1-1]
		}
		if x1 > 0 && y1 > 0 {
			res += prefixSum[y1-1][x1-1]
		}
		return res
	}

	maxArea := 0

	for i := range len(a) {
		for j := i + 1; j < len(a); j++ {
			x1, y1 := toGrid(a[i])
			x2, y2 := toGrid(a[j])

			rx1, rx2 := min(x1, x2), max(x1, x2)
			ry1, ry2 := min(y1, y2), max(y1, y2)
			gridArea := (rx2 - rx1 + 1) * (ry2 - ry1 + 1)

			// O(1) Check: Is the prefixSum indeed gridArea?
			if getSum(rx1, ry1, rx2, ry2) == gridArea {
				realX := abs(a[i].x-a[j].x) + 1
				realY := abs(a[i].y-a[j].y) + 1
				area := realX * realY
				if area > maxArea {
					fmt.Printf("New max area %d found between points %v and %v\n", area, a[i], a[j])
					maxArea = area
				}
			}
		}
	}

	fmt.Printf("Largest area found: %d\n", maxArea)
}
