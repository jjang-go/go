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
	const (
		maxStoreSteps = 24
		maxLoadSteps  = 8
	)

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
			for step := 0; step < maxStoreSteps && m != nil; step++ {
				// Limit load-to-load reuse to nearby loads so we don't extend
				// live ranges across huge blocks and trigger register spills.
				if step <= maxLoadSteps {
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

		// Second pass on block b: eliminate dead stores to the exact same
		// (base, off, size) when no intervening memory read can alias that range.
		eliminateDisjointDeadStores(b)
	}
}

func eliminateDisjointDeadStores(b *ssa.Block) {
	// Map each memory value in b to the loads that read from it.
	var memLoads map[ssa.ID][]*ssa.Value
	for _, v := range b.Values {
		if v.Op == ssaop.OpLoad && v.Args[1].Block == b {
			if memLoads == nil {
				memLoads = make(map[ssa.ID][]*ssa.Value)
			}
			memLoads[v.Args[1].ID] = append(memLoads[v.Args[1].ID], v)
		}
	}
	// Track which memory values have non-load, non-store readers (calls, moves, etc.).
	hasOtherMemReader := make(map[ssa.ID]bool)
	for _, v := range b.Values {
		if v.Op == ssaop.OpLoad || v.Op == ssaop.OpStore || v.Op == ssaop.OpZero ||
			v.Op == ssaop.OpVarDef || v.Op == ssaop.OpVarLive || v.Op == ssaop.OpInlMark ||
			v.Op == ssaop.OpCopy {
			continue
		}
		for _, a := range v.Args {
			if a.Block == b && a.Type.IsMemory() {
				hasOtherMemReader[a.ID] = true
			}
		}
	}
	// Also protect the block's live-out memory (if any control value uses it,
	// or any phi/value in another block uses it — conservatively check Uses).
	// A store in b can only be dead if its ONLY memory-chain successor is another
	// store in b (and any loads reading from its mem state are provably disjoint).
	memChainSuccs := make(map[ssa.ID]int)
	for _, v := range b.Values {
		if v.Type.IsMemory() {
			for _, a := range v.Args {
				if a.Block == b && a.Type.IsMemory() {
					memChainSuccs[a.ID]++
				}
			}
		}
	}

	const maxSteps = 64
	for _, v := range b.Values {
		if v.Op != ssaop.OpStore {
			continue
		}
		stType := ssa.AuxToType(v.Aux)
		if stType == nil {
			continue
		}
		sz := stType.Size()
		if sz <= 0 {
			continue
		}
		base, off := baseOffset(v.Args[0])
		if base == nil {
			continue
		}

		// Walk backwards from v.Args[2] looking for an earlier Store to the exact
		// same (base, off, sz) with no aliasing reads in between.
		m := v.Args[2]
		for step := 0; step < maxSteps && m != nil && m.Block == b; step++ {
			if hasOtherMemReader[m.ID] {
				break
			}
			// Check every load that reads from memory state m.
			aliasedLoad := false
			for _, ld := range memLoads[m.ID] {
				if ld.Op != ssaop.OpLoad {
					continue
				}
				lbase, loff := baseOffset(ld.Args[0])
				lsz := ld.Type.Size()
				if lbase != base || lsz <= 0 || !(loff+lsz <= off || off+sz <= loff) {
					aliasedLoad = true
					break
				}
			}
			if aliasedLoad {
				break
			}
			// Also ensure m is not used outside block b (all uses of m must be
			// accounted for by memLoads[m] + memChainSuccs[m]).
			if int(m.Uses) != len(memLoads[m.ID])+memChainSuccs[m.ID] {
				break
			}

			switch m.Op {
			case ssaop.OpStore:
				mType := ssa.AuxToType(m.Aux)
				if mType == nil {
					m = nil
					continue
				}
				msz := mType.Size()
				if msz <= 0 {
					m = nil
					continue
				}
				mbase, moff := baseOffset(m.Args[0])
				if mbase == base && moff == off && msz == sz {
					// m is completely overwritten by v with no aliasing reads!
					prevMem := m.Args[2]
					m.Reset(ssaop.OpCopy)
					m.AddArg(prevMem)
					m = nil
					continue
				}
				if mbase == base && (moff+msz <= off || off+sz <= moff) {
					m = m.Args[2]
					continue
				}
				m = nil
			case ssaop.OpZero:
				zbase, zoff := baseOffset(m.Args[0])
				zsz := m.AuxInt
				if zbase == base && (zoff+zsz <= off || off+sz <= zoff) {
					m = m.Args[1]
					continue
				}
				m = nil
			case ssaop.OpVarDef, ssaop.OpVarLive, ssaop.OpInlMark:
				m = m.MemoryArg()
			case ssaop.OpCopy:
				m = m.Args[0]
			default:
				m = nil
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
