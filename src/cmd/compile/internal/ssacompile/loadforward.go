// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssacompile

import (
	"cmd/compile/internal/ssa"
	"cmd/compile/internal/ssa/ssaop"
	"cmd/compile/internal/types"
)

// loadForward performs intra-block store-to-load forwarding and redundant load
// elimination across provably disjoint constant offsets from the same base
// pointer. Removing redundant loads also exposes dead intermediate stores to
// the immediately following dse pass.
func loadForward(f *ssa.Func) {
	type loadKey struct {
		mem  ssa.ID
		base ssa.ID
		off  int64
		size int64
	}
	const maxSteps = 64

	seen := make(map[loadKey]*ssa.Value)
	for _, b := range f.Blocks {
		clear(seen)
		for _, v := range b.Values {
			if v.Op != ssaop.OpLoad {
				continue
			}
			typ := v.Type
			if typ.IsMemory() || typ.IsFlags() || typ.IsTuple() || typ.IsVoid() {
				continue
			}
			sz := typ.Size()
			if sz <= 0 {
				continue
			}
			base, off := baseOffset(v.Args[0])
			if base == nil {
				continue
			}

			var replacement *ssa.Value
			m := v.Args[1]
			for step := 0; step < maxSteps && m != nil; step++ {
				// Limit load-to-load reuse to nearby loads so we don't extend
				// live ranges across huge blocks and trigger register spills.
				if step <= 8 {
					if prev := seen[loadKey{mem: m.ID, base: base.ID, off: off, size: sz}]; prev != nil &&
						prev != v && types.Identical(prev.Type, typ) {
						replacement = prev
						break
					}
				}
				if m.Block != b {
					break
				}
				switch m.Op {
				case ssaop.OpStore:
					storeType := ssa.AuxToType(m.Aux)
					if storeType == nil {
						m = nil
						continue
					}
					storeSize := storeType.Size()
					sbase, soff := baseOffset(m.Args[0])
					if sbase == base {
						if soff == off && storeSize == sz && types.Identical(m.Args[1].Type, typ) {
							replacement = m.Args[1]
							m = nil
							continue
						}
						if soff+storeSize <= off || off+sz <= soff {
							m = m.Args[2]
							continue
						}
					}
					m = nil
				case ssaop.OpZero:
					zbase, zoff := baseOffset(m.Args[0])
					zsize := m.AuxInt
					if zbase == base && (zoff+zsize <= off || off+sz <= zoff) {
						m = m.Args[1]
						continue
					}
					m = nil
				case ssaop.OpVarDef, ssaop.OpVarLive, ssaop.OpInlMark:
					m = m.MemoryArg()
				default:
					m = nil
				}
			}

			if replacement != nil {
				v.Reset(ssaop.OpCopy)
				v.AddArg(replacement)
				continue
			}
			key := loadKey{mem: v.Args[1].ID, base: base.ID, off: off, size: sz}
			if _, exists := seen[key]; !exists {
				seen[key] = v
			}
		}
	}
}

func baseOffset(ptr *ssa.Value) (*ssa.Value, int64) {
	var off int64
	for ptr != nil {
		switch ptr.Op {
		case ssaop.OpCopy:
			ptr = ptr.Args[0]
		case ssaop.OpOffPtr:
			off += ptr.AuxInt
			ptr = ptr.Args[0]
		default:
			return ptr, off
		}
	}
	return nil, 0
}
