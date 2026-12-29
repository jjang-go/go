//go:build unix

package gopp_test

import (
	"os"
	"syscall"
	"testing"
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
