package ir

import "go/types"

// VarDef is the declaration/definition for a single variable.
type VarDef interface {
	Def
	Expr
	Stmt
	Parent

	Name() string
	Kind() types.VarKind
	Blank() bool
	RefCount() int

	VarDefNode()
}
