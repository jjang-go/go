// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package walk

import (
	"go/constant"
	"strings"

	"cmd/compile/internal/base"
	"cmd/compile/internal/ir"
	"cmd/compile/internal/typecheck"
	"cmd/compile/internal/types"
	"cmd/internal/src"
)

var unrollLabelSeq int

// goPPUnrollStmtList scans a statement list for small constant-bound counted
// for loops whose induction variable is declared immediately before the loop
// (as lowered by order) and never escapes or outlives the loop. Unrolling turns
// dynamic array indices into constant offsets so later SSA passes can eliminate
// address arithmetic, alias barriers, and redundant memory loads.
func (w *walkState) goPPUnrollStmtList(s []ir.Node) {
	if base.Flag.N != 0 || base.Flag.Cfg.Instrumenting || base.Flag.CompilingRuntime {
		return
	}
	for idx := 0; idx+2 < len(s); idx++ {
		dcl, ok := s[idx].(*ir.Decl)
		if !ok || dcl.Op() != ir.ODCL {
			continue
		}
		iv := dcl.X
		if iv == nil || iv.Class != ir.PAUTO || iv.Addrtaken() || iv.Esc() == ir.EscHeap || !iv.Type().IsInteger() {
			continue
		}
		as, ok := s[idx+1].(*ir.AssignStmt)
		if !ok || as.Op() != ir.OAS || as.X != iv || as.Y == nil || len(as.Init()) != 0 {
			continue
		}
		n, ok := s[idx+2].(*ir.ForStmt)
		if !ok || n.Op() != ir.OFOR {
			continue
		}
		if usesNameBeforeRedecl(s[idx+3:], iv) {
			continue
		}
		unrolled := w.goPPUnrollFor(n, iv, as.Y)
		if unrolled == nil {
			continue
		}
		s[idx] = ir.NewBlockStmt(dcl.Pos(), nil)
		s[idx+1] = ir.NewBlockStmt(as.Pos(), nil)
		s[idx+2] = unrolled
		idx += 2
	}
}

func (w *walkState) goPPUnrollFor(n *ir.ForStmt, iv *ir.Name, startExpr ir.Node) ir.Node {
	if n.Label != nil || len(n.Init()) != 0 || n.Cond == nil || n.Post == nil {
		return nil
	}
	if len(n.Cond.Init()) != 0 || len(n.Post.Init()) != 0 {
		return nil
	}
	start, ok := constInt64(startExpr)
	if !ok {
		return nil
	}

	// Match cond: iv < limit or iv <= limit.
	cond, ok := n.Cond.(*ir.BinaryExpr)
	if !ok || (cond.Op() != ir.OLT && cond.Op() != ir.OLE) || cond.X != iv {
		return nil
	}
	limit, ok := constInt64(cond.Y)
	if !ok {
		return nil
	}

	// Match post: iv += step (unwrapping single-stmt OBLOCK emitted by order).
	postNode := n.Post
	if blk, ok := postNode.(*ir.BlockStmt); ok && len(blk.List) == 1 && len(blk.Init()) == 0 {
		postNode = blk.List[0]
	}
	post, ok := postNode.(*ir.AssignOpStmt)
	if !ok || post.AsOp != ir.OADD || post.X != iv || len(post.Init()) != 0 {
		return nil
	}
	step, ok := constInt64(post.Y)
	if !ok || step <= 0 {
		return nil
	}

	// Compute exact trip count safely without overflow.
	const maxTrips = 16
	var trips int64
	if cond.Op() == ir.OLT {
		if start < limit {
			if limit > 0 && start < limit-1024 {
				return nil
			}
			diff := limit - start
			trips = (diff + step - 1) / step
		}
	} else {
		if start <= limit {
			if limit > 0 && start < limit-1024 {
				return nil
			}
			diff := limit - start
			trips = diff/step + 1
		}
	}
	if trips < 0 || trips > maxTrips {
		return nil
	}
	if trips > 0 && !fitsIntType(iv.Type(), start+trips*step) {
		return nil
	}

	// Check body size and safety (no non-local jumps, closures, heap decls, or writes to iv).
	const (
		maxBodyNodes     = 400
		maxUnrolledNodes = 2500
	)
	bodyNodes := 0
	unsafe := false
	var localLabels map[*types.Sym]bool
	var gotoTargets []*types.Sym
	var localDecls []*ir.Name
	seenDecl := make(map[*ir.Name]bool)
	for _, stmt := range n.Body {
		ir.Visit(stmt, func(x ir.Node) {
			if unsafe {
				return
			}
			bodyNodes++
			if bodyNodes > maxBodyNodes {
				unsafe = true
				return
			}
			switch x.Op() {
			case ir.OBREAK, ir.OCONTINUE, ir.ORETURN,
				ir.ODEFER, ir.OGO, ir.OCLOSURE, ir.OSWITCH, ir.OSELECT, ir.ORANGE,
				ir.OCALL, ir.OCALLINTER:
				unsafe = true
			case ir.OCALLFUNC:
				// Avoid duplicating real call sites (preserves PC-based bisect/profiling
				// and prevents code bloat). Allow hardware-intrinsic leaf calls like math.sqrt.
				call := x.(*ir.CallExpr)
				name := ir.StaticCalleeName(call.Fun)
				if name == nil || name.Sym() == nil || name.Sym().Pkg == nil ||
					name.Sym().Pkg.Path != "math" || name.Sym().Name != "sqrt" {
					unsafe = true
					return
				}
			case ir.OLABEL:
				sym := x.(*ir.LabelStmt).Label
				if sym == nil || !strings.HasPrefix(sym.Name, ".i") {
					unsafe = true
					return
				}
				if localLabels == nil {
					localLabels = make(map[*types.Sym]bool)
				}
				localLabels[sym] = true
			case ir.OGOTO:
				sym := x.(*ir.BranchStmt).Label
				if sym == nil || !strings.HasPrefix(sym.Name, ".i") {
					unsafe = true
					return
				}
				gotoTargets = append(gotoTargets, sym)
			case ir.ODCL:
				v := x.(*ir.Decl).X
				if v.Addrtaken() || v.Esc() == ir.EscHeap || v.Class != ir.PAUTO {
					unsafe = true
					return
				}
				if !seenDecl[v] {
					seenDecl[v] = true
					localDecls = append(localDecls, v)
				}
			case ir.OADDR:
				if x.(*ir.AddrExpr).X == iv {
					unsafe = true
				}
			case ir.OAS:
				if x.(*ir.AssignStmt).X == iv {
					unsafe = true
				}
			case ir.OASOP:
				if x.(*ir.AssignOpStmt).X == iv {
					unsafe = true
				}
			case ir.OAS2, ir.OAS2FUNC, ir.OAS2DOTTYPE, ir.OAS2MAPR, ir.OAS2RECV:
				for _, lhs := range x.(*ir.AssignListStmt).Lhs {
					if lhs == iv {
						unsafe = true
						break
					}
				}
			}
		})
		if unsafe {
			return nil
		}
	}
	for _, sym := range gotoTargets {
		if !localLabels[sym] {
			return nil
		}
	}
	if trips*int64(bodyNodes) > maxUnrolledNodes {
		return nil
	}

	var out ir.Nodes
	for k := int64(0); k < trips; k++ {
		val := start + k*step
		var labelMap map[*types.Sym]*types.Sym
		if len(localLabels) > 0 {
			labelMap = make(map[*types.Sym]*types.Sym, len(localLabels))
			for sym := range localLabels {
				unrollLabelSeq++
				labelMap[sym] = typecheck.LookupNum(".iu", unrollLabelSeq)
			}
		}
		var varMap map[*ir.Name]*ir.Name
		if k > 0 && len(localDecls) > 0 {
			varMap = make(map[*ir.Name]*ir.Name, len(localDecls))
			for _, v := range localDecls {
				varMap[v] = typecheck.TempAt(v.Pos(), w.curfunc, v.Type())
			}
		}
		for _, stmt := range n.Body {
			out.Append(substLoopVar(stmt, iv, val, labelMap, varMap))
		}
	}
	return ir.NewBlockStmt(n.Pos(), out)
}

func usesNameBeforeRedecl(stmts []ir.Node, target *ir.Name) bool {
	for _, stmt := range stmts {
		if dcl, ok := stmt.(*ir.Decl); ok && dcl.Op() == ir.ODCL && dcl.X == target {
			return false
		}
		if ir.Any(stmt, func(x ir.Node) bool { return x == target }) {
			return true
		}
	}
	return false
}

func constInt64(n ir.Node) (int64, bool) {
	if n == nil {
		return 0, false
	}
	switch n.Op() {
	case ir.OLITERAL:
		if n.Val().Kind() != constant.Int {
			return 0, false
		}
		return constant.Int64Val(n.Val())
	case ir.OADD:
		b := n.(*ir.BinaryExpr)
		x, ok1 := constInt64(b.X)
		y, ok2 := constInt64(b.Y)
		if ok1 && ok2 {
			return x + y, true
		}
	case ir.OSUB:
		b := n.(*ir.BinaryExpr)
		x, ok1 := constInt64(b.X)
		y, ok2 := constInt64(b.Y)
		if ok1 && ok2 {
			return x - y, true
		}
	}
	return 0, false
}

func fitsIntType(t interface {
	Size() int64
	IsSigned() bool
}, v int64) bool {
	if t.IsSigned() {
		switch t.Size() {
		case 1:
			return v >= -128 && v <= 127
		case 2:
			return v >= -32768 && v <= 32767
		case 4:
			return v >= -2147483648 && v <= 2147483647
		case 8:
			return true
		}
	} else {
		if v < 0 {
			return false
		}
		switch t.Size() {
		case 1:
			return v <= 255
		case 2:
			return v <= 65535
		case 4:
			return v <= 4294967295
		case 8:
			return true
		}
	}
	return false
}

func substLoopVar(stmt ir.Node, iv *ir.Name, val int64, labelMap map[*types.Sym]*types.Sym, varMap map[*ir.Name]*ir.Name) ir.Node {
	copied := ir.DeepCopy(src.NoXPos, stmt)
	var edit func(ir.Node) ir.Node
	edit = func(x ir.Node) ir.Node {
		if x == iv {
			lit := ir.NewBasicLit(x.Pos(), iv.Type(), constant.MakeInt64(val))
			lit.SetTypecheck(1)
			return lit
		}
		if len(varMap) > 0 {
			if name, ok := x.(*ir.Name); ok {
				if fresh := varMap[name]; fresh != nil {
					return fresh
				}
			}
		}
		if len(labelMap) > 0 {
			switch x.Op() {
			case ir.OLABEL:
				ls := x.(*ir.LabelStmt)
				if fresh := labelMap[ls.Label]; fresh != nil {
					ls.Label = fresh
				}
			case ir.OGOTO:
				bs := x.(*ir.BranchStmt)
				if fresh := labelMap[bs.Label]; fresh != nil {
					bs.Label = fresh
				}
			}
		}
		ir.EditChildren(x, edit)
		// Fold simple constant +/- so nested loop bounds become literals.
		if x.Op() == ir.OADD || x.Op() == ir.OSUB {
			b := x.(*ir.BinaryExpr)
			if v, ok := constInt64(b); ok && b.Type() != nil && b.Type().IsInteger() && fitsIntType(b.Type(), v) {
				lit := ir.NewBasicLit(b.Pos(), b.Type(), constant.MakeInt64(v))
				lit.SetTypecheck(1)
				return lit
			}
		}
		return x
	}
	return edit(copied)
}
