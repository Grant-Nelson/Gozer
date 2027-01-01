package ir

import (
	"go/token"

	"github.com/Grant-Nelson/Gozer/compiler/ir/enums/directiveFlag"
)

type FlagDirective struct {
	// FlagPos is the location that this directive is being defined.
	FlagPos token.Pos

	Flag  directiveFlag.DirectiveFlag
	Value bool
}

var _ Directive = (*FlagDirective)(nil)

func (*FlagDirective) DirectiveNode() {}

func (n *FlagDirective) Pos() token.Pos       { return n.FlagPos }
func (n *FlagDirective) Clone(c *Cloner) Node { return c.ShallowCopy(n) }

func (n *FlagDirective) String() string {
	if n.Value {
		return n.Flag.String()
	}
	return `!` + n.Flag.String()
}
