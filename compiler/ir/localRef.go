package ir

import (
	"go/token"
	"go/types"
)

// LocalRef is an identifier referencing a local variable.
type LocalRef struct {
	// RefPos is the identifier position for this reference.
	RefPos token.Pos

	// Def is the definition this reference is referencing.
	Def *LocalDef
}

var (
	_ Expr   = (*LocalRef)(nil)
	_ Stmt   = (*LocalRef)(nil)
	_ Ref    = (*LocalRef)(nil)
	_ VarRef = (*LocalRef)(nil)
)

func (*LocalRef) ExprNode()   {}
func (*LocalRef) StmtNode()   {}
func (*LocalRef) RefNode()    {}
func (*LocalRef) VarRefNode() {}

func (n *LocalRef) Pos() token.Pos       { return n.RefPos }
func (n *LocalRef) Type() types.Type     { return n.Def.Type() }
func (n *LocalRef) Kind() types.VarKind  { return n.Def.Kind() }
func (n *LocalRef) Object() types.Object { return n.Def.Object() }
func (n *LocalRef) String() string       { return `ref ` + toString(n.Object()) }

func (n *LocalRef) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Def = c.Copy(n.Def)
	return n2
}
