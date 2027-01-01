package ir

import (
	"fmt"
	"go/token"
	"slices"

	"github.com/Grant-Nelson/Gozer/avail/predicate"
)

// Block represents a statement block defining a set of statements.
// Typically a statement block should have no flow control (mainly loops)
// except for exiting the block or for inlined flow (like a small if-statement).
// See [README.md]
type Block struct {
	// Index is the ones-based index of this block in the full set of blocks
	// for a package. 0 or less if not assigned an index yet.
	Index int

	// Hint is a string to help debug block creation.
	Hint string

	// Body is the list of statements for this block.
	// A block is invalid when there are no statements.
	Body []Stmt

	// Prior are the predecessor flow control nodes
	// for a block can transition to this block.
	Prior []FlowCtrl

	// Follow are the successor flow control nodes
	// that this block can transition to block.
	Follow []FlowCtrl

	// Params are the parameters that are passed into this block
	// when it is called and are available inside the block.
	//
	// This will not contain any parameters needed for the closure
	// including any receiver and any type dictionaries.
	Params []*LocalDef
}

var (
	_ Node   = (*Block)(nil)
	_ Parent = (*Block)(nil)
)

func (n *Block) String() string {
	var hint, tail string
	if len(n.Hint) > 0 {
		hint = `<` + n.Hint + `> `
	}
	if len(n.Body) > 0 {
		tail = nlStr + linesString(n.Body) + nlStr
	}
	return fmt.Sprintf("block %d (%s)%s{%s}", n.Index, csvString(n.Params), hint, tail)
}

func (n *Block) Pos() token.Pos {
	if n == nil || len(n.Body) <= 0 || n.Body[0] == nil {
		return token.NoPos
	}
	return n.Body[0].Pos()
}

func (n *Block) ChildCount() int { return len(n.Body) }
func (n *Block) Children(yield ChildYield) {
	_ = YieldSlice(&n.Body, yield)
}

func (n *Block) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Body = c.CloneSlice(n.Body)
	n2.Prior = c.CopySlice(n.Prior)
	n2.Prior = c.CopySlice(n.Prior)
	n2.Params = c.CopySlice(n.Params)
	return n2
}

// LastStmt gets the last statement in the block or nil if empty.
func (n *Block) LastStmt() Stmt {
	if max := len(n.Body) - 1; max >= 0 {
		return n.Body[max]
	}
	return nil
}

func (n *Block) RemoveFollow(flowCtrl FlowCtrl) bool {
	index := slices.IndexFunc(n.Follow, predicate.Equal(flowCtrl))
	if index < 0 {
		return false
	}
	n.Follow = slices.Delete(n.Follow, index, index+1)
	return true
}
