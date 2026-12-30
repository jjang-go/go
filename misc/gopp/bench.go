package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

//go:noinline
func sum(b []byte) uint64 {
	var n uint64
	for _, x := range b {
		n += uint64(x)
	}
	return n
}

//go:noinline
func seeded(b []byte, start uint64) uint64 {
	n := start
	for _, x := range b {
		n += uint64(x)
	}
	return n
}

//go:noinline
func last(b []byte) (uint64, byte) {
	var n uint64
	var x byte = 77
	for _, x = range b {
		n += uint64(x)
	}
	return n, x
}
func main() {
	length := 2 << 20
	if len(os.Args) > 1 {
		length, _ = strconv.Atoi(os.Args[1])
	}
	b := make([]byte, length)
	for i := range b {
		b[i] = byte(i*37 + 11)
	}
	if len(os.Args) == 1 {
		if sum(nil) != 0 {
			panic("nil")
		}
		for off := 0; off < 32; off++ {
			for _, base := range []int{0, 64, 128, 65536, 131072, 1048576} {
				var want uint64
				for i := 0; i < base+68; i++ {
					if i >= base-3 {
						s := b[off : off+i]
						l := byte(77)
						if i > 0 {
							l = s[i-1]
						}
						q, x := last(s)
						if sum(s) != want || seeded(s, ^uint64(9)) != want-10 || q != want || l != x {
							panic(fmt.Sprint(off, "/", i))
						}
					}
					want += uint64(b[off+i])
				}
			}
		}
		fmt.Println("PASS")
		return
	}
	size, _ := strconv.Atoi(os.Args[1])
	iters := min(2000000, 67108864/size)
	b = b[:size]
	var sink uint64
	start := time.Now()
	for i := 0; i < iters; i++ {
		sink += sum(b)
	}
	fmt.Println(time.Since(start).Nanoseconds(), sink)
}
