package ir

import (
	"go/token"
	"go/types"
	"strings"

	"github.com/Grant-Nelson/Gozer/avail/assert"
)

// GlobalDef is the declaration/definition for a single package level variable.
type GlobalDef struct {
	// Comment for this variable.
	Comment string

	// Directives attached to this variable.
	Directives []Directive

	// VarObj is the object for this variable.
	VarObj *types.Var
}

var (
	_ Def    = (*GlobalDef)(nil)
	_ Expr   = (*GlobalDef)(nil)
	_ Stmt   = (*GlobalDef)(nil)
	_ Parent = (*GlobalDef)(nil)
	_ VarDef = (*GlobalDef)(nil)
)

func (*GlobalDef) ExprNode()   {}
func (*GlobalDef) DefNode()    {}
func (*GlobalDef) StmtNode()   {}
func (*GlobalDef) VarDefNode() {}

func (n *GlobalDef) Pos() token.Pos       { return n.VarObj.Pos() }
func (n *GlobalDef) Type() types.Type     { return n.VarObj.Type() }
func (n *GlobalDef) Object() types.Object { return n.VarObj }
func (n *GlobalDef) Name() string         { return n.VarObj.Name() }
func (n *GlobalDef) Kind() types.VarKind  { return n.VarObj.Kind() }
func (n *GlobalDef) Blank() bool          { return n.Name() == `_` }

func (n *GlobalDef) Ref(refPos token.Pos) *GlobalRef {
	return &GlobalRef{
		RefPos:  refPos,
		Def:     n,
		Pointer: true,
	}
}

func (n *GlobalDef) String() string {
	buf := &strings.Builder{}
	buf.WriteString(trimComment(n.Comment))
	buf.WriteString(directiveLinesString(n.Directives))

	if n.VarObj == nil {
		buf.WriteString(`<missing global var obj>`)
	} else if n.Blank() {
		buf.WriteString(`_`)
	} else {
		assert.Eq(n.VarObj.Kind(), types.PackageVar)
		buf.WriteString(`global def `)
		buf.WriteString(toString(n.VarObj))
	}
	return buf.String()
}

func (n *GlobalDef) ChildCount() int { return len(n.Directives) }

func (n *GlobalDef) Children(yield ChildYield) {
	_ = YieldSlice(&n.Directives, yield)
}

func (n *GlobalDef) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Directives = c.CloneSlice(n.Directives)
	return n2
}
