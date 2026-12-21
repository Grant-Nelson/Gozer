package ir

import (
	"go/token"

	"github.com/Grant-Nelson/Gozer/avail/iterator"
	"github.com/Grant-Nelson/Gozer/avail/stack"
)

// Parent is the interface any parent node should implement.
type Parent interface {
	// ChildCount returns the number of child nodes of this node.
	//
	// This value will be equal to or slightly larger than the number
	// of yields from `Children` because this count may include nil children.
	// This is useful to quickly preallocate memory for the children.
	//
	// To get an exact count of non-nil children, count the number of
	// yields from `Children`.
	ChildCount() int

	// Children will call yield for all children to this node in read order.
	// This will not return references to nodes that are not directly
	// child node of this node. This must not yield a nil node.
	Children(yield func(Node) bool)
}

type NodeConstraint interface {
	Node
	comparable
}

// YieldNode will call the given yield for a non-nil node.
// Returns false if yield returns false for this node, otherwise true.
func YieldNode[T NodeConstraint](n T, yield func(Node) bool) bool {
	var zero T
	return n == zero || yield(n)
}

// YieldSlice will call the given yield for all nodes in the given slice.
// This will not yield nil nodes in the given slice.
// Returns false if yield returns false for any value, otherwise true.
func YieldSlice[T NodeConstraint, S ~[]T](s S, yield func(Node) bool) bool {
	var zero T
	for _, n := range s {
		if n != zero && !yield(n) {
			return false
		}
	}
	return true
}

// WalkStep will be returned from a walk. One instance is reused
// for each step so don't hold onto the instance.
type WalkStep struct {
	// Node is the node in this step.
	Node Node

	// Skip can be set to true so that the children of the current
	// Node will not be walked.
	// This will be defaulted to false for each node. To stop all iteration,
	// return false from the iterator or break/return from the for-range.
	Skip bool
}

func WalkNodes[T Node](roots ...T) iterator.Iterator[Node] {
	return Walk(roots...).Select(func(s *WalkStep) Node { return s.Node })
}

func Walk[T Node](roots ...T) iterator.Iterator[*WalkStep] {
	s := stack.New[Node]()
	s.Grow(len(roots))
	s.PushSeq(iterator.Iterate(roots).OfType[Node]())
	return WalkStack(s)
}

// WalkStack will walk all the nodes and child nodes in the given stack.
// The given stack can be reused in consecutive walks to reuse preallocated
// stack capacity.
func WalkStack(roots stack.Stack[Node]) iterator.Iterator[*WalkStep] {
	return func(yield func(*WalkStep) bool) {
		step := &WalkStep{}
		for node := range roots.PopAll() {
			step.Node = node
			step.Skip = false
			if !yield(step) {
				return
			}
			if !step.Skip {
				if p, ok := node.(Parent); ok {
					roots.Grow(p.ChildCount())
					roots.PushSeq(p.Children)
				}
			}
		}
	}
}

// WalkStepWithParents will be returned from a walk
// when the parents are being tracked.
// One instance is reused for each step so don't hold onto the instance.
type WalkStepWithParents struct {
	WalkStep

	// Parents is the stack of parents.
	// May be nil if parents are not being tracked.
	Parents stack.Stack[Node]

	// Indices is the index of this node in the parents.
	// May be nil if indices are not being tracked.
	Indices stack.Stack[int]
}

func (s *WalkStepWithParents) Parent() Node {
	if s.Parents != nil {
		return s.Parents.Peek()
	}
	return nil
}

func (s *WalkStepWithParents) Index() int {
	if s.Indices != nil {
		return s.Indices.Peek()
	}
	return 0
}

func (s *WalkStepWithParents) Depth() int {
	if s.Parents != nil {
		return s.Parents.Count()
	}
	if s.Indices != nil {
		return s.Indices.Count()
	}
	return 0
}

type walkEndNode struct{}

var _ Node = (*walkEndNode)(nil)
var walkEndNodeSingleton = &walkEndNode{}

func (*walkEndNode) Pos() token.Pos { return token.NoPos }
func (*walkEndNode) String() string { return `walkEndNode` }

func WalkWithParents[T Node](roots ...T) iterator.Iterator[*WalkStepWithParents] {
	s := stack.New[Node]()
	p := stack.New[Node]()
	i := stack.New[int]()
	s.Grow(len(roots))
	s.PushSeq(iterator.Iterate(roots).OfType[Node]())
	return WalkStackWithParents(s, p, i)
}

func WalkStackWithParents(roots, parents stack.Stack[Node], indices stack.Stack[int]) iterator.Iterator[*WalkStepWithParents] {
	return func(yield func(*WalkStepWithParents) bool) {
		step := &WalkStepWithParents{
			Parents: parents,
			Indices: indices,
		}
		for node := range roots.PopAll() {
			if node == walkEndNodeSingleton {
				if parents != nil {
					parents.Pop()
				}
				if indices != nil {
					indices.Pop()
				}
				continue
			}
			if indices != nil && !indices.Empty() {
				*indices.PeekRef()++
			}
			step.Node = node
			step.Skip = false
			if !yield(step) {
				return
			}
			if !step.Skip {
				if p, ok := node.(Parent); ok {
					if pCount := p.ChildCount(); pCount > 0 {
						roots.Push(walkEndNodeSingleton)
						if parents != nil {
							parents.Push(node)
						}
						if indices != nil {
							indices.Push(-1)
						}
						roots.Grow(p.ChildCount())
						roots.PushSeq(p.Children)
					}
				}
			}
		}
	}
}
