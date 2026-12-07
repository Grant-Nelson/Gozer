package ir

import (
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// VarDef is the declaration/definition for a single variable.
type VarDef struct {
	// Comment for this variable.
	Comment string

	// Directives attached to this variable.
	Directives []Directive

	// VarObj is the object for this variable.
	VarObj *types.Var

	// Parent is the type that this type is a field of.
	// If nil, then this type is not a field.
	Parent *TypeDef

	// Value is the optional initial assigned of the variable or
	// nil to initialize to zero or the variable is a parameter.
	Value Expr

	// Refs are all the references to this variable.
	// These are not walked as children of this reference.
	Refs []*VarRef
}

var (
	_ Expr   = (*VarDef)(nil)
	_ Def    = (*VarDef)(nil)
	_ Expr   = (*VarDef)(nil)
	_ Stmt   = (*VarDef)(nil)
	_ Parent = (*VarDef)(nil)
)

func (*VarDef) ExprNode() {}
func (*VarDef) DefNode()  {}
func (*VarDef) StmtNode() {}

func (n *VarDef) Pos() token.Pos       { return n.VarObj.Pos() }
func (n *VarDef) Type() types.Type     { return n.VarObj.Type() }
func (n *VarDef) Object() types.Object { return n.VarObj }
func (n *VarDef) Name() string         { return n.VarObj.Name() }
func (n *VarDef) Kind() types.VarKind  { return n.VarObj.Kind() }
func (n *VarDef) Blank() bool          { return n.Name() == `_` }
func (n *VarDef) RefCount() int        { return len(n.Refs) }

func (n *VarDef) Ref(refPos token.Pos) *VarRef {
	// Do not assume the references are sorted.
	i := slices.IndexFunc(n.Refs, posMatch[*VarRef](refPos))
	if i >= 0 {
		return n.Refs[i]
	}
	ref := &VarRef{
		RefPos: refPos,
		Def:    n,
	}
	n.Refs = append(n.Refs, ref)
	slices.SortFunc(n.Refs, cmpPos)
	return ref
}

func (n *VarDef) String() string {
	comment := trimComment(n.Comment)
	result := `_`
	if n.VarObj == nil {
		result = `<missing var obj>`
	} else if !n.Blank() {
		result = toString(n.VarObj)
		switch n.VarObj.Kind() {
		case types.FieldVar, types.ParamVar, types.ResultVar:
			result, _ = strings.CutPrefix(result, `var `)
		default:
			result = `def ` + result
		}
	}
	if n.Value != nil {
		result += ` = ` + toString(n.Value)
	}
	return comment + result
}

func (n *VarDef) ChildCount() int { return 1 + len(n.Directives) }

func (n *VarDef) Children(yield func(Node) bool) {
	_ = YieldSlice(n.Directives, yield) &&
		YieldNode(n.Value, yield)
}
