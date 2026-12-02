package ir

import (
	"go/token"
	"go/types"
)

// VarRef is an identifier referencing a variable.
type VarRef struct {
	// RefPos is the identifier position for this reference.
	RefPos token.Pos

	// Def is the definition this reference is referencing.
	Def *VarDef
}

var (
	_ Expr = (*VarRef)(nil)
	_ Stmt = (*VarRef)(nil)
	_ Ref  = (*VarRef)(nil)
)

func (*VarRef) ExprNode() {}
func (*VarRef) StmtNode() {}
func (*VarRef) RefNode()  {}

func (n *VarRef) Pos() token.Pos       { return n.RefPos }
func (n *VarRef) Type() types.Type     { return n.Def.Type() }
func (n *VarRef) Object() types.Object { return n.Def.Object() }
func (n *VarRef) String() string       { return `ref ` + toString(n.Object()) }
