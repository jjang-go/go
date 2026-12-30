//go:build unix

package gopp_test

import (
	"math"
	"os"
	"syscall"
	"testing"
	"unsafe"
)

//go:noinline
func byteSumDirect(b []byte) uint64 {
	var n uint64
	for _, x := range b {
		n += uint64(x)
	}
	return n
}

//go:noinline
func byteSumSeeded(b []byte, start uint64) uint64 {
	n := start
	for _, x := range b {
		n += uint64(x)
	}
	return n
}

//go:noinline
func byteSumLast(b []byte) (uint64, byte) {
	var n uint64
	var x byte = 77
	for _, x = range b {
		n += uint64(x)
	}
	return n, x
}

func scalarSum(b []byte) uint64 {
	var n uint64
	for i := 0; i < len(b); i++ {
		n += uint64(b[i])
	}
	return n
}

// TestGuardPageNoOOBRead places slices flush against PROT_NONE guard pages on
// both the leading and trailing edges. Any 1-byte over-read triggers SIGSEGV.
func TestGuardPageNoOOBRead(t *testing.T) {
	page := os.Getpagesize()
	// Allocate [guard | data | guard] = 3 pages.
	mem, err := syscall.Mmap(-1, 0, 3*page, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		t.Fatalf("mmap failed: %v", err)
	}
	defer syscall.Munmap(mem)

	if err := syscall.Mprotect(mem[:page], syscall.PROT_NONE); err != nil {
		t.Fatalf("mprotect leading guard failed: %v", err)
	}
	if err := syscall.Mprotect(mem[2*page:], syscall.PROT_NONE); err != nil {
		t.Fatalf("mprotect trailing guard failed: %v", err)
	}

	data := mem[page : 2*page]
	for i := range data {
		data[i] = byte((i*37 + 11) & 0xff)
	}

	sizes := make([]int, 0, 140)
	for n := 0; n <= 130; n++ {
		sizes = append(sizes, n)
	}
	sizes = append(sizes, 255, 256, 257, 512, 1024, page-1, page)

	for _, n := range sizes {
		if n > page {
			continue
		}
		// Flush against leading PROT_NONE page (start = data[0]).
		lead := data[:n]
		wantLead := scalarSum(lead)
		if got := byteSumDirect(lead); got != wantLead {
			t.Fatalf("lead direct n=%d: got %d, want %d", n, got, wantLead)
		}
		if got := byteSumSeeded(lead, 19); got != wantLead+19 {
			t.Fatalf("lead seeded n=%d: got %d, want %d", n, got, wantLead+19)
		}
		gotL, gotLast := byteSumLast(lead)
		wantLast := byte(77)
		if n > 0 {
			wantLast = lead[n-1]
		}
		if gotL != wantLead || gotLast != wantLast {
			t.Fatalf("lead last n=%d: got (%d,%d), want (%d,%d)", n, gotL, gotLast, wantLead, wantLast)
		}

		// Flush against trailing PROT_NONE page (end = data[page]).
		trail := data[page-n : page]
		wantTrail := scalarSum(trail)
		if got := byteSumDirect(trail); got != wantTrail {
			t.Fatalf("trail direct n=%d: got %d, want %d", n, got, wantTrail)
		}
		if got := byteSumSeeded(trail, 19); got != wantTrail+19 {
			t.Fatalf("trail seeded n=%d: got %d, want %d", n, got, wantTrail+19)
		}
		gotT, gotTLast := byteSumLast(trail)
		wantTLast := byte(77)
		if n > 0 {
			wantTLast = trail[n-1]
		}
		if gotT != wantTrail || gotTLast != wantTLast {
			t.Fatalf("trail last n=%d: got (%d,%d), want (%d,%d)", n, gotT, gotTLast, wantTrail, wantTLast)
		}
	}
}

//go:noinline
func vecAddF64(c, a, b []float64) {
	for i := range c {
		c[i] = a[i] + b[i]
	}
}

//go:noinline
func vecMulF64(c, a, b []float64) {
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

// TestGuardPageVecOps verifies zero OOB reads/writes for float64 add/mul and
// int64 sum against leading and trailing PROT_NONE guard pages, plus overlap.
func TestGuardPageVecOps(t *testing.T) {
	page := os.Getpagesize()
	allocGuarded := func() ([]byte, func()) {
		mem, err := syscall.Mmap(-1, 0, 3*page, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
		if err != nil {
			t.Fatalf("mmap failed: %v", err)
		}
		if err := syscall.Mprotect(mem[:page], syscall.PROT_NONE); err != nil {
			t.Fatalf("mprotect leading failed: %v", err)
		}
		if err := syscall.Mprotect(mem[2*page:], syscall.PROT_NONE); err != nil {
			t.Fatalf("mprotect trailing failed: %v", err)
		}
		return mem[page : 2*page], func() { syscall.Munmap(mem) }
	}

	rawA, freeA := allocGuarded()
	defer freeA()
	rawB, freeB := allocGuarded()
	defer freeB()
	rawC, freeC := allocGuarded()
	defer freeC()

	maxElems := page / 8
	fA := unsafe.Slice((*float64)(unsafe.Pointer(&rawA[0])), maxElems)
	fB := unsafe.Slice((*float64)(unsafe.Pointer(&rawB[0])), maxElems)
	fC := unsafe.Slice((*float64)(unsafe.Pointer(&rawC[0])), maxElems)
	for i := 0; i < maxElems; i++ {
		fA[i] = float64(i)*1.25 - 10.5
		fB[i] = float64(i%17)*0.5 + 3.0
	}

	for _, n := range []int{0, 1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 31, 32, 33, 64, maxElems - 1, maxElems} {
		// Leading edge
		vecAddF64(fC[:n], fA[:n], fB[:n])
		for i := 0; i < n; i++ {
			if math.Float64bits(fC[i]) != math.Float64bits(fA[i]+fB[i]) {
				t.Fatalf("lead add n=%d i=%d mismatch", n, i)
			}
		}
		vecMulF64(fC[:n], fA[:n], fB[:n])
		for i := 0; i < n; i++ {
			if math.Float64bits(fC[i]) != math.Float64bits(fA[i]*fB[i]) {
				t.Fatalf("lead mul n=%d i=%d mismatch", n, i)
			}
		}
		// Trailing edge flush against PROT_NONE page
		off := maxElems - n
		vecAddF64(fC[off:], fA[off:], fB[off:])
		for i := 0; i < n; i++ {
			if math.Float64bits(fC[off+i]) != math.Float64bits(fA[off+i]+fB[off+i]) {
				t.Fatalf("trail add n=%d i=%d mismatch", n, i)
			}
		}
		vecMulF64(fC[off:], fA[off:], fB[off:])
		for i := 0; i < n; i++ {
			if math.Float64bits(fC[off+i]) != math.Float64bits(fA[off+i]*fB[off+i]) {
				t.Fatalf("trail mul n=%d i=%d mismatch", n, i)
			}
		}
	}

	// Partial overlap must match forward scalar semantics (c = a[1:]).
	ov := make([]float64, 40)
	want := make([]float64, 40)
	ones := make([]float64, 40)
	for i := range ov {
		ov[i] = float64(i)
		want[i] = float64(i)
		ones[i] = 1.0
	}
	vecAddF64(ov[1:], ov[:39], ones[:39])
	for i := 0; i < 39; i++ {
		want[1+i] = want[i] + ones[i]
	}
	for i := range ov {
		if ov[i] != want[i] {
			t.Fatalf("overlap add i=%d: got %v, want %v", i, ov[i], want[i])
		}
	}

	// int64 sum against leading & trailing guard pages
	iA := unsafe.Slice((*int64)(unsafe.Pointer(&rawA[0])), maxElems)
	for i := 0; i < maxElems; i++ {
		iA[i] = int64(i*37-1000) * 1000003
	}
	for _, n := range []int{0, 1, 2, 3, 4, 7, 8, 15, 16, 17, 33, maxElems - 1, maxElems} {
		var wantL, wantT int64
		for i := 0; i < n; i++ {
			wantL += iA[i]
			wantT += iA[maxElems-n+i]
		}
		if got := vecSumI64(iA[:n]); got != wantL {
			t.Fatalf("lead sumi64 n=%d: got %d, want %d", n, got, wantL)
		}
		if got := vecSumI64(iA[maxElems-n:]); got != wantT {
			t.Fatalf("trail sumi64 n=%d: got %d, want %d", n, got, wantT)
		}
	}
}
