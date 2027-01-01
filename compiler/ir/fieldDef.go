package ir

import (
	"go/token"
	"go/types"
	"strings"

	"github.com/Grant-Nelson/Gozer/avail/assert"
)

// FieldDef is the declaration/definition for a single field variable.
type FieldDef struct {
	// Comment for this variable.
	Comment string

	// Directives attached to this variable.
	Directives []Directive

	// VarObj is the object for this variable.
	VarObj *types.Var

	// Parent is the type that this type is a field of.
	Parent *TypeDef
}

var (
	_ Def    = (*FieldDef)(nil)
	_ Expr   = (*FieldDef)(nil)
	_ Stmt   = (*FieldDef)(nil)
	_ Parent = (*FieldDef)(nil)
	_ VarDef = (*FieldDef)(nil)
)

func (*FieldDef) ExprNode()   {}
func (*FieldDef) DefNode()    {}
func (*FieldDef) StmtNode()   {}
func (*FieldDef) VarDefNode() {}

func (n *FieldDef) Pos() token.Pos       { return n.VarObj.Pos() }
func (n *FieldDef) Type() types.Type     { return n.VarObj.Type() }
func (n *FieldDef) Object() types.Object { return n.VarObj }
func (n *FieldDef) Name() string         { return n.VarObj.Name() }
func (n *FieldDef) Kind() types.VarKind  { return n.VarObj.Kind() }
func (n *FieldDef) Blank() bool          { return n.Name() == `_` }

func (n *FieldDef) Ref(refPos token.Pos) *FieldRef {
	return &FieldRef{
		RefPos: refPos,
		Def:    n,
	}
}

func (n *FieldDef) String() string {
	buf := &strings.Builder{}
	buf.WriteString(trimComment(n.Comment))
	buf.WriteString(directiveLinesString(n.Directives))

	if n.VarObj == nil {
		buf.WriteString(`<missing field var obj>`)
	} else if n.Blank() {
		buf.WriteString(`_`)
	} else {
		assert.Eq(n.VarObj.Kind(), types.FieldVar)
		result, _ := strings.CutPrefix(toString(n.VarObj), `var `)
		buf.WriteString(result)
	}
	return buf.String()
}

func (n *FieldDef) ChildCount() int { return len(n.Directives) }

func (n *FieldDef) Children(yield ChildYield) {
	_ = YieldSlice(&n.Directives, yield)
}

func (n *FieldDef) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Directives = c.CloneSlice(n.Directives)
	n2.Parent = c.Copy(n.Parent)
	return n2
}
