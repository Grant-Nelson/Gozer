package ir

import "go/types"

// VarRef is an identifier referencing a variable.
type VarRef interface {
	Expr
	Stmt
	Ref

	Kind() types.VarKind

	VarRefNode()
}
