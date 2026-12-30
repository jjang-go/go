// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package walk

import (
	"cmd/compile/internal/base"
	"cmd/compile/internal/ir"
	"cmd/compile/internal/ssagen"
	"cmd/compile/internal/typecheck"
	"cmd/compile/internal/types"
	"cmd/internal/sys"
)

// goPPVecRange recognizes 100% bit-exact 1D vector range loops on amd64 and
// lowers them to runtime-CPUID AVX2/SSE2 helpers:
//   - for i := range dst { dst[i] = a[i] + b[i] }  ([]float64)
//   - for i := range dst { dst[i] = a[i] * b[i] }  ([]float64)
//   - for _, x := range a { sum += x }             ([]int64)
func (w *walkState) goPPVecRange(r *ir.RangeStmt) ir.Node {
	if ssagen.Arch.LinkArch.Family != sys.AMD64 || base.Flag.N != 0 || base.Flag.Cfg.Instrumenting || base.Flag.CompilingRuntime {
		return nil
	}
	if r.Label != nil || !r.Def || len(r.Body) != 1 || len(r.Init()) != 0 {
		return nil
	}
	if fast := w.goPPVecBinF64(r); fast != nil {
		return fast
	}
	return w.goPPVecSumI64(r)
}

func (w *walkState) goPPVecBinF64(r *ir.RangeStmt) ir.Node {
	if r.Value != nil {
		return nil
	}
	idx, ok := r.Key.(*ir.Name)
	if !ok || !ir.DeclaredBy(idx, r) || idx.Addrtaken() || idx.Class != ir.PAUTO {
		return nil
	}
	dst, ok := r.X.(*ir.Name)
	if !ok || !types.Identical(dst.Type(), types.NewSlice(types.Types[types.TFLOAT64])) {
		return nil
	}
	as, ok := r.Body[0].(*ir.AssignStmt)
	if !ok || as.Op() != ir.OAS || len(as.Init()) != 0 {
		return nil
	}
	lhs, ok := as.X.(*ir.IndexExpr)
	if !ok || lhs.X != dst || lhs.Index != idx {
		return nil
	}
	bin, ok := as.Y.(*ir.BinaryExpr)
	if !ok || (bin.Op() != ir.OADD && bin.Op() != ir.OMUL) {
		return nil
	}
	ax, ok := bin.X.(*ir.IndexExpr)
	bx, ok2 := bin.Y.(*ir.IndexExpr)
	if !ok || !ok2 || ax.Index != idx || bx.Index != idx {
		return nil
	}
	a, ok := ax.X.(*ir.Name)
	b, ok2 := bx.X.(*ir.Name)
	if !ok || !ok2 || !types.Identical(a.Type(), dst.Type()) || !types.Identical(b.Type(), dst.Type()) {
		return nil
	}
	fn := "goPPVecAddF64"
	if bin.Op() == ir.OMUL {
		fn = "goPPVecMulF64"
	}
	var init ir.Nodes
	call := w.mkcall(fn, nil, &init, dst, a, b)
	if len(init) > 0 {
		init.Append(call)
		return ir.NewBlockStmt(r.Pos(), init)
	}
	return call
}

func (w *walkState) goPPVecSumI64(r *ir.RangeStmt) ir.Node {
	if !ir.IsBlank(r.Key) {
		return nil
	}
	a, ok := r.X.(*ir.Name)
	if !ok || !types.Identical(a.Type(), types.NewSlice(types.Types[types.TINT64])) {
		return nil
	}
	v, ok := r.Value.(*ir.Name)
	if !ok || !ir.DeclaredBy(v, r) || v.Addrtaken() || v.Class != ir.PAUTO {
		return nil
	}
	as, ok := r.Body[0].(*ir.AssignOpStmt)
	if !ok || as.AsOp != ir.OADD || as.Y != v || len(as.Init()) != 0 {
		return nil
	}
	sum, ok := as.X.(*ir.Name)
	if !ok || (sum.Class != ir.PAUTO && sum.Class != ir.PPARAMOUT) || sum.Addrtaken() || sum.Type() != types.Types[types.TINT64] {
		return nil
	}
	var init ir.Nodes
	val := w.mkcall("goPPVecSumI64", sum.Type(), &init, a)
	stmt := typecheck.Stmt(w.curfunc, ir.NewAssignOpStmt(r.Pos(), ir.OADD, sum, val))
	stmt.(ir.InitNode).SetInit(init)
	return w.walkStmt(stmt)
}
