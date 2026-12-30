// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"internal/cpu"
	"unsafe"
)

//go:noescape
func goPPVecAddF64AVX2(dst, a, b *float64, n int)

//go:noescape
func goPPVecAddF64SSE2(dst, a, b *float64, n int)

//go:noescape
func goPPVecMulF64AVX2(dst, a, b *float64, n int)

//go:noescape
func goPPVecMulF64SSE2(dst, a, b *float64, n int)

//go:noescape
func goPPVecSumI64AVX2(a *int64, n int) int64

//go:noescape
func goPPVecSumI64SSE2(a *int64, n int) int64

func goPPPartialOverlapF64(dst, src *float64, n int) bool {
	dp := uintptr(unsafe.Pointer(dst))
	sp := uintptr(unsafe.Pointer(src))
	if dp == sp {
		return false
	}
	bytes := uintptr(n) * 8
	return dp < sp+bytes && sp < dp+bytes
}

const goPPVecChunk = 8192 // 64 KiB per assembly block for GC safepoints

func goPPVecAddF64(dst, a, b []float64) {
	n := len(dst)
	if n == 0 {
		return
	}
	_ = a[n-1]
	_ = b[n-1]
	dp, ap, bp := &dst[0], &a[0], &b[0]
	if goPPPartialOverlapF64(dp, ap, n) || goPPPartialOverlapF64(dp, bp, n) {
		for i := 0; i < n; i++ {
			dst[i] = a[i] + b[i]
		}
		return
	}
	if cpu.X86.HasAVX2 {
		for n > goPPVecChunk {
			goPPVecAddF64AVX2(&dst[0], &a[0], &b[0], goPPVecChunk)
			dst = dst[goPPVecChunk:]
			a = a[goPPVecChunk:]
			b = b[goPPVecChunk:]
			n -= goPPVecChunk
		}
		goPPVecAddF64AVX2(&dst[0], &a[0], &b[0], n)
		return
	}
	for n > goPPVecChunk {
		goPPVecAddF64SSE2(&dst[0], &a[0], &b[0], goPPVecChunk)
		dst = dst[goPPVecChunk:]
		a = a[goPPVecChunk:]
		b = b[goPPVecChunk:]
		n -= goPPVecChunk
	}
	goPPVecAddF64SSE2(&dst[0], &a[0], &b[0], n)
}

func goPPVecMulF64(dst, a, b []float64) {
	n := len(dst)
	if n == 0 {
		return
	}
	_ = a[n-1]
	_ = b[n-1]
	dp, ap, bp := &dst[0], &a[0], &b[0]
	if goPPPartialOverlapF64(dp, ap, n) || goPPPartialOverlapF64(dp, bp, n) {
		for i := 0; i < n; i++ {
			dst[i] = a[i] * b[i]
		}
		return
	}
	if cpu.X86.HasAVX2 {
		for n > goPPVecChunk {
			goPPVecMulF64AVX2(&dst[0], &a[0], &b[0], goPPVecChunk)
			dst = dst[goPPVecChunk:]
			a = a[goPPVecChunk:]
			b = b[goPPVecChunk:]
			n -= goPPVecChunk
		}
		goPPVecMulF64AVX2(&dst[0], &a[0], &b[0], n)
		return
	}
	for n > goPPVecChunk {
		goPPVecMulF64SSE2(&dst[0], &a[0], &b[0], goPPVecChunk)
		dst = dst[goPPVecChunk:]
		a = a[goPPVecChunk:]
		b = b[goPPVecChunk:]
		n -= goPPVecChunk
	}
	goPPVecMulF64SSE2(&dst[0], &a[0], &b[0], n)
}

func goPPVecSumI64(a []int64) int64 {
	n := len(a)
	if n == 0 {
		return 0
	}
	var sum int64
	if cpu.X86.HasAVX2 {
		for n > goPPVecChunk {
			sum += goPPVecSumI64AVX2(&a[0], goPPVecChunk)
			a = a[goPPVecChunk:]
			n -= goPPVecChunk
		}
		return sum + goPPVecSumI64AVX2(&a[0], n)
	}
	for n > goPPVecChunk {
		sum += goPPVecSumI64SSE2(&a[0], goPPVecChunk)
		a = a[goPPVecChunk:]
		n -= goPPVecChunk
	}
	return sum + goPPVecSumI64SSE2(&a[0], n)
}
