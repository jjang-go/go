//go:build ignore

package main

import (
	"fmt"
	"math"
	"runtime"
	"strings"
)

//go:noinline
func byteSum(b []byte) uint64 {
	var n uint64
	for _, x := range b {
		n += uint64(x)
	}
	return n
}

type body struct {
	x, y, z, vx, vy, vz, mass float64
}

//go:noinline
func advanceBodies(b *[5]body, dt float64) {
	for i := 0; i < 5; i++ {
		bi := &b[i]
		for j := i + 1; j < 5; j++ {
			bj := &b[j]
			dx := bi.x - bj.x
			dy := bi.y - bj.y
			dz := bi.z - bj.z
			d2 := dx*dx + dy*dy + dz*dz
			mag := dt / (d2 * math.Sqrt(d2))
			bi.vx -= dx * bj.mass * mag
			bi.vy -= dy * bj.mass * mag
			bi.vz -= dz * bj.mass * mag
			bj.vx += dx * bi.mass * mag
			bj.vy += dy * bi.mass * mag
			bj.vz += dz * bi.mass * mag
		}
	}
	for i := 0; i < 5; i++ {
		b[i].x += dt * b[i].vx
		b[i].y += dt * b[i].vy
		b[i].z += dt * b[i].vz
	}
}

type treeNode struct{ l, r *treeNode }

func buildTree(d int) *treeNode {
	if d <= 0 {
		return &treeNode{}
	}
	return &treeNode{buildTree(d - 1), buildTree(d - 1)}
}

func measureAllocs(fn func()) (uint64, uint64) {
	runtime.GC()
	var m1, m2 runtime.MemStats
	runtime.ReadMemStats(&m1)
	fn()
	runtime.ReadMemStats(&m2)
	return m2.Mallocs - m1.Mallocs, m2.TotalAlloc - m1.TotalAlloc
}

func main() {
	buf := make([]byte, 4096)
	for i := range buf {
		buf[i] = byte(i*37 + 11)
	}
	var sink uint64
	mBytes, bBytes := measureAllocs(func() {
		for i := 0; i < 10000; i++ {
			sink += byteSum(buf)
		}
	})

	bodies := [5]body{
		{x: 1, y: 2, z: 3, mass: 39.4},
		{x: 4, y: -1, z: 0.5, mass: 0.03},
		{x: 8, y: 4, z: -0.4, mass: 0.01},
		{x: 12, y: -15, z: -0.2, mass: 0.002},
		{x: 15, y: -25, z: 0.1, mass: 0.002},
	}
	mNbody, bNbody := measureAllocs(func() {
		for i := 0; i < 10000; i++ {
			advanceBodies(&bodies, 0.01)
		}
	})

	var treeSink *treeNode
	mTree, bTree := measureAllocs(func() {
		for i := 0; i < 64; i++ {
			treeSink = buildTree(10)
		}
	})

	var strSink int
	mStr, bStr := measureAllocs(func() {
		for i := 0; i < 1000; i++ {
			var sb strings.Builder
			sb.WriteString("item_")
			sb.WriteByte(byte('0' + i%10))
			strSink += len(sb.String())
		}
	})

	if sink == 0 || bodies[0].x == 0 || treeSink == nil || strSink == 0 {
		panic("unexpected zero")
	}
	fmt.Printf("bytesum %d %d\n", mBytes, bBytes)
	fmt.Printf("nbody %d %d\n", mNbody, bNbody)
	fmt.Printf("binarytrees %d %d\n", mTree, bTree)
	fmt.Printf("strings %d %d\n", mStr, bStr)
}
