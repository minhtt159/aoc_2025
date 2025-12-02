package main

import (
	"bufio"
	"log"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type pair struct {
	n1 string
	i1 int
	n2 string
	i2 int
}

func readinput(filename string) []pair {
	a := []pair{}
	r := regexp.MustCompile(`(\d+)-(\d+),?`)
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
		line := scanner.Text()
		b := r.FindAllStringSubmatch(line, -1)
		for part := range b {
			n1 := b[part][1]
			n2 := b[part][2]
			i1, _ := strconv.Atoi(n1)
			i2, _ := strconv.Atoi(n2)
			a = append(a, pair{n1, i1, n2, i2})
			println(n1, n2)
		}
	}
	return a
}

func generateIDs(l, r int) []int {
	res := []int{}
	lenL := len(strconv.Itoa(l))
	lenR := len(strconv.Itoa(r))
	for lenT := lenL; lenT <= lenR; lenT++ {
		if lenT%2 != 0 {
			continue
		}
		i := lenT / 2
		prefixL := int(math.Pow10(i - 1)) // i = 2 -> 10
		prefixR := int(math.Pow10(i)) - 1 // i = 2 -> 99
		for p := prefixL; p <= prefixR; p++ {
			strPrefixL := strconv.Itoa(p)
			candidate, _ := strconv.Atoi(strings.Repeat(strPrefixL, 2))
			if candidate > r {
				break
			}
			if candidate >= l {
				res = append(res, candidate)
			}
		}
	}
	return res
}

func generateIDs2(l, r int) []int {
	res := []int{}
	lenL := len(strconv.Itoa(l))
	lenR := len(strconv.Itoa(r))
	seen := make(map[int]bool)
	for lenT := lenL; lenT <= lenR; lenT++ {
		// All possible smaller range
		for i := 1; i <= lenT/2; i++ {
			if lenT%i != 0 {
				continue
			}
			repCount := lenT / i
			prefixL := int(math.Pow10(i - 1)) // i = 2 -> 10
			prefixR := int(math.Pow10(i)) - 1 // i = 2 -> 99
			for p := prefixL; p <= prefixR; p++ {
				strPrefixL := strconv.Itoa(p)
				candidate, _ := strconv.Atoi(strings.Repeat(strPrefixL, repCount))
				if candidate > r {
					break
				}
				if candidate >= l {
					if _, exist := seen[candidate]; !exist {
						seen[candidate] = true
						res = append(res, candidate)
					}
				}
			}
		}
	}
	return res
}

func main() {
	a := readinput("02.txt")
	// a := readinput("input.txt")
	res := 0
	for p := range a {
		// b := generateIDs(a[p].i1, a[p].i2)
		b := generateIDs2(a[p].i1, a[p].i2)
		for i := range b {
			// print(b[i], " ")
			res += b[i]
		}
		// println("")
	}
	println("Result:", res)
}
