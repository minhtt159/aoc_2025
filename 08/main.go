package main

import (
	"bufio"
	"log"
	"os"
	"regexp"
	"sort"
	"strconv"
)

type pos struct {
	x, y, z int
}

type pair struct {
	a, b, dist int
}

type DSU struct {
	parent     []int
	size       []int
	components int
}

func NewDSU(n int) *DSU {
	parent := make([]int, n)
	size := make([]int, n)
	for i := range n {
		parent[i] = i
		size[i] = 1
	}
	return &DSU{
		parent:     parent,
		size:       size,
		components: n,
	}
}

func (d *DSU) Find(x int) int {
	if d.parent[x] != x {
		d.parent[x] = d.Find(d.parent[x])
	}
	return d.parent[x]
}

func (d *DSU) Union(a, b int) bool {
	ra := d.Find(a)
	rb := d.Find(b)
	if ra == rb {
		return false
	}
	if d.size[ra] < d.size[rb] {
		ra, rb = rb, ra
	}
	d.parent[rb] = ra
	d.size[ra] += d.size[rb]
	d.components--
	return true
}

func readinput(filename string) []pos {
	res := []pos{}
	r := regexp.MustCompile(`(\d+),(\d+),(\d+)`)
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
		z, _ := strconv.Atoi(parsed[3])
		res = append(res, pos{x, y, z})
	}
	return res
}

// Eucildian distance
func dist(a, b pos) int {
	return (a.x-b.x)*(a.x-b.x) + (a.y-b.y)*(a.y-b.y) + (a.z-b.z)*(a.z-b.z)
}

func main() {
	// a := readinput("08.txt")
	// limit := 10
	a := readinput("input.txt")
	limit := 1000

	// Generate distance pair
	distMap := []pair{}
	for i := 0; i < len(a)-1; i++ {
		for j := i + 1; j < len(a); j++ {
			distance := dist(a[i], a[j])
			distMap = append(distMap, pair{i, j, distance})
		}
	}
	// Sort distances
	sort.Slice(distMap, func(i, j int) bool {
		return distMap[i].dist < distMap[j].dist
	})

	dsu1 := NewDSU(len(a))
	dsu2 := NewDSU(len(a))
	var lastI, lastJ int

	for i, p := range distMap {
		if i < limit {
			// Part 1 - only get the first 'limit' shortest connections
			dsu1.Union(p.a, p.b)
		}
		// Part 2 - until all connected
		if dsu2.Union(p.a, p.b) {
			lastI, lastJ = p.a, p.b
			if dsu2.components == 1 {
				// done
				break
			}
		}
	}

	// Part 1
	circuitSize := make(map[int]int)
	for i := range a {
		root := dsu1.Find(i)
		circuitSize[root]++
	}
	// Collect sizes and sort descending
	sizes := make([]int, 0, len(circuitSize))
	for _, sz := range circuitSize {
		sizes = append(sizes, sz)
	}
	sort.Slice(sizes, func(i, j int) bool { return sizes[i] > sizes[j] })
	// size of sizes > 3, trust me bro
	println(sizes[0] * sizes[1] * sizes[2])

	// Part 2
	println(a[lastI].x * a[lastJ].x)
}
