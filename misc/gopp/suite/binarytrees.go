package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type node struct {
	left, right *node
}

func makeTree(depth int) *node {
	if depth <= 0 {
		return &node{}
	}
	return &node{left: makeTree(depth - 1), right: makeTree(depth - 1)}
}

func checkTree(n *node) int {
	if n.left == nil {
		return 1
	}
	return 1 + checkTree(n.left) + checkTree(n.right)
}

func main() {
	maxDepth := 14
	if len(os.Args) > 1 {
		maxDepth, _ = strconv.Atoi(os.Args[1])
	}
	const minDepth = 4
	if maxDepth < minDepth+2 {
		maxDepth = minDepth + 2
	}
	start := time.Now()
	total := checkTree(makeTree(maxDepth + 1))
	longLived := makeTree(maxDepth)
	for depth := minDepth; depth <= maxDepth; depth += 2 {
		iters := 1 << (maxDepth - depth + minDepth)
		for i := 0; i < iters; i++ {
			total += checkTree(makeTree(depth))
		}
	}
	total += checkTree(longLived)
	fmt.Printf("%d %d\n", time.Since(start).Nanoseconds(), total)
}
