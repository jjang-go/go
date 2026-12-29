// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package walk_test

import (
	"math"
	"testing"
)

//go:noinline
func unrollConditionalZeroInit(cond [6]bool) [6]int {
	var out [6]int
	for i := 0; i < 6; i++ {
		var x int
		if cond[i] {
			x = i + 10
		}
		out[i] = x
	}
	return out
}

//go:noinline
func unrollConditionalStructInit(cond [4]bool) [4]int {
	type pair struct{ a, b int }
	var out [4]int
	for i := 0; i < 4; i++ {
		var p pair
		if cond[i] {
			p.a = i + 1
		} else {
			p.b = (i + 1) * 10
		}
		out[i] = p.a + p.b
	}
	return out
}

//go:noinline
func unrollNestedTriangularWithInline(a *[5]float64) float64 {
	var sum float64
	for i := 0; i < 5; i++ {
		for j := i + 1; j < 5; j++ {
			d := a[i] - a[j]
			sum += math.Sqrt(d*d + 1.0)
		}
	}
	return sum
}

//go:noinline
func aliasedPointersStoreLoad(p1, p2 *[4]int) int {
	p1[0] = 10
	p1[1] = 20
	p2[0] = 99 // may alias p1[0]
	return p1[0] + p1[1]
}

//go:noinline
func disjointDeadStoreAndForward(p *[4]int) int {
	p[0] = 1
	p[1] = 2
	p[0] = p[0] + p[1] + 5 // p[0] = 8
	p[2] = p[0] + p[1]     // p[2] = 10
	p[0] = p[2] + 3        // overwrites earlier p[0] = 8 -> p[0] = 13
	return p[0] + p[1] + p[2]
}

func TestGoPPUnrollAndLoadForwardSoundness(t *testing.T) {
	got := unrollConditionalZeroInit([6]bool{true, false, true, false, false, true})
	want := [6]int{10, 0, 12, 0, 0, 15}
	if got != want {
		t.Fatalf("unrollConditionalZeroInit = %v, want %v", got, want)
	}

	gotS := unrollConditionalStructInit([4]bool{true, false, true, false})
	wantS := [4]int{1, 20, 3, 40}
	if gotS != wantS {
		t.Fatalf("unrollConditionalStructInit = %v, want %v", gotS, wantS)
	}

	arr := [5]float64{1, 2, 4, 7, 11}
	gotF := unrollNestedTriangularWithInline(&arr)
	var wantF float64
	for i := 0; i < 5; i++ {
		for j := i + 1; j < 5; j++ {
			d := arr[i] - arr[j]
			wantF += math.Sqrt(d*d + 1.0)
		}
	}
	if math.Abs(gotF-wantF) > 1e-12 {
		t.Fatalf("unrollNestedTriangularWithInline = %.15f, want %.15f", gotF, wantF)
	}

	var buf [4]int
	if got := aliasedPointersStoreLoad(&buf, &buf); got != 119 {
		t.Fatalf("aliasedPointersStoreLoad(aliased) = %d, want 119", got)
	}
	var buf1, buf2 [4]int
	if got := aliasedPointersStoreLoad(&buf1, &buf2); got != 30 {
		t.Fatalf("aliasedPointersStoreLoad(disjoint) = %d, want 30", got)
	}

	var d [4]int
	if got := disjointDeadStoreAndForward(&d); got != 25 || d[0] != 13 || d[1] != 2 || d[2] != 10 {
		t.Fatalf("disjointDeadStoreAndForward = %d, d=%v; want 25, [13 2 10 0]", got, d)
	}
}
