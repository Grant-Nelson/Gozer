package ir

import (
	"go/token"
	"go/types"
	"iter"
)

// Package is the IR for a whole package.
type Package struct {
	// FileSet is the information about the source files from the AST.
	FileSet *token.FileSet

	// Name is the short name for this package.
	Name string

	// Path is the path that would be used to import this package.
	Path string

	// Comment for this function declaration.
	Comment string

	// Directives attached to the package.
	Directives []Directive

	// Sizes are the sizes for the architecture.
	// For example TS and JS will have 32-bit `int`, `uint`, and `uintptr`.
	Sizes types.Sizes

	// Imports are the packages that are imported by this package.
	Imports []*ImportDef

	// Types is the collection of types for this package.
	Types []*TypeDef

	// Consts is the collection of const values for this package.
	Consts []*ConstDef

	// Vars is the collection of global variables for this package.
	Vars []*GlobalDef

	// Funcs is the collection of top level functions for this package.
	// This does not include methods nor nested functions.
	Funcs []*FuncDef
}

var (
	_ Node   = (*Package)(nil)
	_ Parent = (*Package)(nil)
)

func (p *Package) Pos() token.Pos { return token.NoPos }

func (p *Package) String() string {
	result := `package{` + nlStr
	if len(p.Name) > 0 {
		result += indentStr + `Name: ` + p.Name + nlStr
	}
	if len(p.Path) > 0 && p.Path != `command-line-arguments` {
		result += indentStr + `Path: ` + p.Path + nlStr
	}
	result += groupString(`Imports`, p.Imports)
	result += groupString(`Types`, p.Types)
	result += groupString(`Consts`, p.Consts)
	result += groupString(`Vars`, p.Vars)
	result += groupString(`Funcs`, p.Funcs)
	return result + `}`
}

func (p *Package) ChildCount() int {
	return len(p.Directives) +
		len(p.Types) +
		len(p.Consts) +
		len(p.Vars) +
		len(p.Funcs)
}

func (p *Package) Children(yield ChildYield) {
	_ = YieldSlice(&p.Directives, yield) &&
		YieldSlice(&p.Types, yield) &&
		YieldSlice(&p.Consts, yield) &&
		YieldSlice(&p.Vars, yield) &&
		YieldSlice(&p.Funcs, yield)
}

func (n *Package) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Directives = c.CloneSlice(n.Directives)
	n2.Imports = c.CloneSlice(n.Imports)
	n2.Types = c.CloneSlice(n.Types)
	n2.Consts = c.CloneSlice(n.Consts)
	n2.Vars = c.CloneSlice(n.Vars)
	n2.Funcs = c.CloneSlice(n.Funcs)
	return n2
}

func (p *Package) AllFunc() iter.Seq[*FuncDef] {
	var fnGroup func(fns []*FuncDef, yield func(*FuncDef) bool) bool
	fnGroup = func(fns []*FuncDef, yield func(*FuncDef) bool) bool {
		for _, fn := range fns {
			if !yield(fn) {
				return false
			}
			if !fnGroup(fn.AnonFuncs, yield) {
				return false
			}
		}
		return true
	}
	return func(yield func(*FuncDef) bool) {
		if !fnGroup(p.Funcs, yield) {
			return
		}
		for _, ty := range p.Types {
			if !fnGroup(ty.Methods, yield) {
				return
			}
		}
	}
}

func (p *Package) FindFunc(name string) *FuncDef {
	for _, fn := range p.Funcs {
		if fn.Name() == name {
			return fn
		}
	}
	return nil
}

func (p *Package) FindType(name string) *TypeDef {
	for _, t := range p.Types {
		if t.Name() == name {
			return t
		}
	}
	return nil
}
