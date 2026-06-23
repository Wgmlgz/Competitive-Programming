package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

// region template

var RunEnv = "judge"

func IsLocal() bool {
	return RunEnv == "local"
}

var Dbg = func(vals ...any) {}
var BeforeTest = func(int) {}
var AfterAll = func() {}

type Int = int64

func ri(r io.Reader) Int {
	var t Int
	fmt.Fscan(r, &t)
	return t
}

func rv(r io.Reader, n Int) []Int {
	var v []Int

	for range n {
		v = append(v, ri(r))
	}

	return v
}

func abs(x Int) Int {
	if x < 0 {
		return -x
	}
	return x
}

type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

func sums[T Number](a []T) T {
	var total T
	for _, x := range a {
		total += x
	}
	return total
}

func pow(x, y Int) Int {
	if y < 0 {
		log.Panicln("can't int pow y < 0")
	}

	if y == 0 {
		return 1
	}
	if y == 1 {
		return x
	}

	if y%2 == 1 {
		return pow(x, y-1) * x
	} else {
		t := pow(x, y/2)
		return t * t
	}
}

func If[T any](condition bool, a, b T) T {
	if condition {
		return a
	}
	return b
}

func Count[T comparable](slice []T, target T) int {
	count := 0
	for _, v := range slice {
		if v == target {
			count++
		}
	}
	return count
}

func main() {
	var r io.Reader

	if IsLocal() {
		file, err := os.Open("input.txt")
		if err != nil {
			log.Fatal(err)
		}
		defer file.Close()

		r = file
	} else {
		r = os.Stdin
	}

	t := ri(r)
	for i := Int(1); i <= t; i++ {
		BeforeTest(int(i))
		solve(r)
	}
	AfterAll()
}

// endregion

func solve(r io.Reader) {
	fmt.Println("hi")
}
