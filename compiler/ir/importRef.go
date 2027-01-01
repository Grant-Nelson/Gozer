package ir

import (
	"go/token"
	"go/types"
)

type ImportRef struct {
	// RefPos is the identifier position for this reference.
	RefPos token.Pos

	// Def is the definition this reference is referencing.
	Def *ImportDef
}

var (
	_ Expr = (*ImportRef)(nil)
	_ Stmt = (*ImportRef)(nil)
	_ Ref  = (*ImportRef)(nil)
)

func (*ImportRef) ExprNode() {}
func (*ImportRef) StmtNode() {}
func (*ImportRef) RefNode()  {}

func (n *ImportRef) Pos() token.Pos       { return n.RefPos }
func (n *ImportRef) Type() types.Type     { return n.Def.Type() }
func (n *ImportRef) Object() types.Object { return n.Def.Object() }
func (n *ImportRef) Decl() *ImportDef     { return n.Def }
func (n *ImportRef) String() string       { return toString(n.Def) }

func (n *ImportRef) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Def = c.Copy(n.Def)
	return n2
}
