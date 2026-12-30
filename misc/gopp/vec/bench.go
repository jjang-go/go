package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

//go:noinline
func vecAdd(c, a, b []float64) {
	for i := range c {
		c[i] = a[i] + b[i]
	}
}

//go:noinline
func vecMul(c, a, b []float64) {
	for i := range c {
		c[i] = a[i] * b[i]
	}
}

//go:noinline
func vecSumI64(a []int64) int64 {
	var s int64
	for _, x := range a {
		s += x
	}
	return s
}

func main() {
	op := os.Args[1]
	n, _ := strconv.Atoi(os.Args[2])
	iters := max(10, 4194304/n)

	switch op {
	case "vadd", "vmul":
		a := make([]float64, n)
		b := make([]float64, n)
		c := make([]float64, n)
		for i := 0; i < n; i++ {
			a[i] = float64((i*17+3)%1024) * 0.25
			b[i] = float64((i*31+7)%1024) * 0.125
		}
		start := time.Now()
		var sink float64
		for it := 0; it < iters; it++ {
			if op == "vadd" {
				vecAdd(c, a, b)
			} else {
				vecMul(c, a, b)
			}
			sink += c[it%n]
		}
		fmt.Printf("%d %.6f\n", time.Since(start).Nanoseconds(), sink)
	case "sumi64":
		a := make([]int64, n)
		for i := 0; i < n; i++ {
			a[i] = int64((i*37+11)%10000 - 5000)
		}
		start := time.Now()
		var sink int64
		for it := 0; it < iters; it++ {
			sink += vecSumI64(a)
		}
		fmt.Printf("%d %d\n", time.Since(start).Nanoseconds(), sink)
	default:
		panic("unknown op: " + op)
	}
}
