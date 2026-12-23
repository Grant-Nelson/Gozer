package ir

import (
	"github.com/Grant-Nelson/Gozer/avail/assert"
	"github.com/Grant-Nelson/Gozer/avail/faults"
	"github.com/Grant-Nelson/Gozer/avail/iterator"
	"github.com/Grant-Nelson/Gozer/avail/predicate"
	"github.com/Grant-Nelson/Gozer/avail/stack"
)

// Parent is the interface any parent node should implement.
type Parent interface {
	// ChildCount returns the number of child nodes of this node.
	//
	// This value will be equal to or slightly larger than the number
	// of non-nil children that will be yielded from `Children`.
	// This is useful to quickly preallocate memory for the children.
	ChildCount() int

	// Children will call yield for all children to this node in read order.
	// This will not return references to nodes that are not directly
	// child node of this node. This will not return nil pointers to a node
	// however the node may be nil. The pointers are to the fields in the
	// node that may be populated by a child. If the children are in a slice
	// the node pointer will be given for each element in the slice
	Children(yield ChildYield)
}

type ChildAccessor interface {
	Get() Node
	Set(n Node)
}

type ChildYield = func(ChildAccessor) bool

type NodeConstraint interface {
	Node
	comparable
}

type fieldAccessor[T NodeConstraint, P *T] struct{ p P }

func (a *fieldAccessor[T, P]) Get() Node {
	var zero T
	if v := *a.p; v != zero {
		return v
	}
	return nil
}

func (a *fieldAccessor[T, P]) Set(n Node) {
	if t, ok := n.(T); ok {
		*(a.p) = t
	}
	panic(faults.New(`failed to set a field via a walk: wrong type`).
		WithTypeFor[T](`field type`).
		With(`current`, a.Get()).
		WithTypeOf(`got type`, n).
		With(`got`, n))
}

// YieldNode will call the given yield for a non-nil node.
// Returns false if yield returns false for this node, otherwise true.
func YieldNode[T NodeConstraint, P *T](p P, yield ChildYield) bool {
	assert.NotNil(p)
	return yield(&fieldAccessor[T, P]{p: p})
}

type sliceAccessor[T NodeConstraint, S ~[]T] struct {
	s S
	i int
}

func (a *sliceAccessor[T, P]) Get() Node {
	var zero T
	if v := a.s[a.i]; v != zero {
		return v
	}
	return nil
}

func (a *sliceAccessor[T, P]) Set(n Node) {
	if t, ok := n.(T); ok {
		a.s[a.i] = t
		return
	}
	panic(faults.New(`failed to set a slice field via a walk: wrong type`).
		WithTypeFor[T](`element type`).
		With(`current`, a.Get()).
		With(`index`, a.i).
		WithTypeOf(`got type`, n).
		With(`got`, n))
}

// YieldSlice will call the given yield for all nodes in the given slice.
// This will not yield nil nodes in the given slice.
// Returns false if yield returns false for any value, otherwise true.
func YieldSlice[T NodeConstraint, S ~[]T](s S, yield ChildYield) bool {
	for i := range s {
		if !yield(&sliceAccessor[T, S]{s: s, i: i}) {
			return false
		}
	}
	return true
}

// WalkStep will be returned from a walk. One instance is reused
// for each step so don't hold onto the instance.
type WalkStep struct {
	ChildAccessor

	// Skip can be set to true so that the children of the current
	// Node will not be walked.
	// This will be defaulted to false for each node. To stop all iteration,
	// return false from the iterator or break/return from the for-range.
	Skip bool
}

func WalkNodes[T NodeConstraint](roots ...T) iterator.Iterator[Node] {
	return Walk(roots...).
		Select(func(s *WalkStep) Node { return s.Get() }).
		Where(predicate.IsNotZero[Node]())
}

func Walk[T NodeConstraint](roots ...T) iterator.Iterator[*WalkStep] {
	s := stack.New[ChildAccessor]()
	s.Grow(len(roots))
	YieldSlice(roots, func(a ChildAccessor) bool {
		s.PushOne(a)
		return true
	})
	return walkStack(s)
}

// WalkStack will walk all the nodes and child nodes in the given stack.
// The given stack can be reused in consecutive walks to reuse preallocated
// stack capacity.
func walkStack(roots stack.Stack[ChildAccessor]) iterator.Iterator[*WalkStep] {
	return func(yield func(*WalkStep) bool) {
		defer roots.Clear()
		step := &WalkStep{}
		for a := range roots.PopAll() {
			step.ChildAccessor = a
			step.Skip = false
			if !yield(step) {
				return
			}
			if !step.Skip {
				if node := a.Get(); node != nil {
					if p, ok := node.(Parent); ok {
						roots.Grow(p.ChildCount())
						roots.PushSeq(p.Children)
					}
				}
			}
		}
	}
}
