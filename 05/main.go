package main

import (
	"bufio"
	"log"
	"os"
	"regexp"
	"sort"
	"strconv"
	"time"
)

type pair struct {
	l int
	r int
}

func readinput(filename string) ([]pair, []int) {
	res := []pair{}
	res2 := []int{}
	r := regexp.MustCompile(`^(\d+)-(\d+)$`)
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
		if s == "" {
			break
		}
		parsed := r.FindStringSubmatch(s)
		a1, _ := strconv.Atoi(parsed[1])
		b1, _ := strconv.Atoi(parsed[2])
		res = append(res, pair{a1, b1})
	}
	for scanner.Scan() {
		s := scanner.Text()
		c1, _ := strconv.Atoi(s)
		res2 = append(res2, c1)
	}
	return res, res2
}

func main() {
	start := time.Now()
	// dic, a := readinput("05.txt")
	dic, a := readinput("input.txt")
	res := 0
	res2 := 0
	fresh := []pair{}
	sort.Slice(dic, func(i, j int) bool { return dic[i].l < dic[j].l })
	for _, p1 := range dic {
		if len(fresh) == 0 || p1.l > fresh[len(fresh)-1].r {
			fresh = append(fresh, p1)
		} else if p1.r > fresh[len(fresh)-1].r {
			fresh[len(fresh)-1].r = p1.r
		}
	}
	for _, v := range a {
		for _, p := range fresh {
			if v >= p.l && v <= p.r {
				// fresh
				res++
				break
			}
		}
	}
	println(res)

	for _, p := range fresh {
		res2 += p.r - p.l + 1
		// println(p.l, p.r)
	}
	println(res2)

	println("Time:", time.Since(start).Nanoseconds(), "ns")
}
