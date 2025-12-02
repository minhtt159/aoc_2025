package main

import (
	"bufio"
	"log"
	"os"
	"regexp"
	"strconv"
)

type pair struct {
	r string
	i int
}

func readinput(filename string) []pair {
	a := []pair{}
	r := regexp.MustCompile(`([LR])(\d+)`)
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
		a1, b1 := r.FindStringSubmatch(line)[1], r.FindStringSubmatch(line)[2]
		i, err := strconv.Atoi(b1)
		if err != nil {
			log.Fatal(err)
		}
		if a1 == "R" {
			a = append(a, pair{"R", i})
		} else {
			a = append(a, pair{"L", i})
		}
	}
	return a
}

func main() {
	// arr := readinput("01.txt")
	arr := readinput("input.txt")
	res := 50
	out := 0
	out2 := 0
	for i := range arr {
		prev := res
		extras := arr[i].i / 100
		val := arr[i].i % 100

		// Calculate new position
		if arr[i].r == "R" {
			res = res - val
		} else {
			res = res + val
		}

		// Stablize position and count
		if res == 0 || res == 100 {
			// end pos == 0
			out += 1
		} else if (res < 0 || res > 100) && prev != 0 {
			// passing through 0
			extras += 1
		}

		res = (res + 100) % 100
		out2 += extras
		// if arr[i].r == "R" {
		// 	print(prev, " - ")
		// } else {
		// 	print(prev, " + ")
		// }
		// println(arr[i].i, "=", res, out, extras)
	}
	println(out)
	println(out + out2)
}
