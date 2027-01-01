package ir

import (
	"go/token"
	"go/types"
)

// FieldRef is an identifier referencing a field variable.
type FieldRef struct {
	// RefPos is the identifier position for this reference.
	RefPos token.Pos

	// Def is the definition this reference is referencing.
	Def *FieldDef
}

var (
	_ Expr   = (*FieldRef)(nil)
	_ Stmt   = (*FieldRef)(nil)
	_ Ref    = (*FieldRef)(nil)
	_ VarRef = (*FieldRef)(nil)
)

func (*FieldRef) ExprNode()   {}
func (*FieldRef) StmtNode()   {}
func (*FieldRef) RefNode()    {}
func (*FieldRef) VarRefNode() {}

func (n *FieldRef) Pos() token.Pos       { return n.RefPos }
func (n *FieldRef) Type() types.Type     { return n.Def.Type() }
func (n *FieldRef) Kind() types.VarKind  { return n.Def.Kind() }
func (n *FieldRef) Object() types.Object { return n.Def.Object() }
func (n *FieldRef) String() string       { return `field ref ` + toString(n.Object()) }

func (n *FieldRef) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Def = c.Copy(n.Def)
	return n2
}
