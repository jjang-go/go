// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

//go:noescape
func goPPSumBlock(b []byte) uint64

// Keep individual assembly calls bounded, with safe points between blocks.
func goPPLargeSum(b []byte) uint64 {
	var n uint64
	for len(b) > 65536 {
		n += goPPSumBlock(b[:65536])
		b = b[65536:]
	}
	return n + goPPSumBlock(b)
}

//go:noescape
func goPPByteSum(b []byte) uint64
