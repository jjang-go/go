// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package inline

import (
	"cmd/compile/internal/base"
	"cmd/compile/internal/ir"
)

// goppInlineMaxBudget is a conservative budget boost for small functions whose
// inlining unlocks escape-analysis allocation elimination (such as returning
// string([]byte)) or eliminates call overhead on tight scalar parsing loops.
const goppInlineMaxBudget = 128

// goppInlineBudget returns an elevated inline budget for eligible small
// functions, or inlineMaxBudget when no boost applies.
func goppInlineBudget(fn *ir.Func) int32 {
	if fn == nil || base.Flag.N != 0 || base.Flag.CompilingRuntime || base.Flag.Cfg.Instrumenting {
		return inlineMaxBudget
	}
	sig := fn.Type()
	if sig == nil || sig.NumResults() != 1 {
		return inlineMaxBudget
	}
	resType := sig.Results()[0].Type
	if resType == nil || (!resType.IsString() && !resType.IsInteger() && !resType.IsFloat() && !resType.IsBoolean()) {
		return inlineMaxBudget
	}

	hasBytesToStr := false
	hasLoop := false
	hasComplexCall := false
	ir.VisitList(fn.Body, func(n ir.Node) {
		if hasComplexCall {
			return
		}
		switch n.Op() {
		case ir.OBYTES2STR:
			hasBytesToStr = true
		case ir.OFOR, ir.ORANGE:
			hasLoop = true
		case ir.OCALLINTER, ir.OGO, ir.ODEFER, ir.ORECOVER, ir.OCLOSURE:
			hasComplexCall = true
		case ir.OCALLFUNC:
			call := n.(*ir.CallExpr)
			if name := ir.StaticCalleeName(call.Fun); name != nil && name.Func != nil && name.Func.Inl != nil {
				// Calling an already-inlinable small helper is fine.
				return
			}
			hasComplexCall = true
		}
	})
	if hasComplexCall {
		return inlineMaxBudget
	}
	if (resType.IsString() && hasBytesToStr) || hasLoop {
		return goppInlineMaxBudget
	}
	return inlineMaxBudget
}
