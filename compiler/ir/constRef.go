package ir

import (
	"go/token"
	"go/types"
)

type ConstRef struct {
	// RefPos is the identifier position for this reference.
	RefPos token.Pos

	// Def is the definition this reference is referencing.
	Def *ConstDef
}

var (
	_ Expr = (*ConstRef)(nil)
	_ Stmt = (*ConstRef)(nil)
	_ Ref  = (*ConstRef)(nil)
)

func (*ConstRef) ExprNode() {}
func (*ConstRef) StmtNode() {}
func (*ConstRef) RefNode()  {}

func (n *ConstRef) Pos() token.Pos       { return n.RefPos }
func (n *ConstRef) Type() types.Type     { return n.Def.Type() }
func (n *ConstRef) Object() types.Object { return n.Def.ConstObj }
func (n *ConstRef) String() string       { return `ref ` + toString(n.Def.Object()) }

func (n *ConstRef) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Def = c.Copy(n.Def)
	return n2
}
