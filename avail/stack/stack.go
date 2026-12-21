package stack

import "github.com/Grant-Nelson/Gozer/avail/iterator"

// Stack using a singular lined list with tombs for dead nodes
// that can be reused. This stack is designed to work very well
// with depth first traversal of a tree.
type Stack[T any] interface {
	// Count is the number of values in the stack.
	Count() int

	// Empty indicates there are no values in the stack.
	Empty() bool

	// Capacity it the number of values this stack can hold before
	// it needs to allocate more nodes.
	Capacity() int

	// Grow will increase the capacity of the stack until
	// greater than or equal to the give capacity.
	// Returns this stack so calls can be chained.
	Grow(capacity int) Stack[T]

	// Trim removes any excess capacity.
	//
	// This also copies the stack into a new allocation of nodes
	// so that large allocated node footprints tha are only partially
	// used when `Trim` is called can be garbage collected.
	//
	// Returns this stack so calls can be chained.
	Trim() Stack[T]

	// Clear will remove all the values from the stack.
	// Returns this stack so calls can be chained.
	Clear() Stack[T]

	// Iterate will walk through the stack's values from the top
	// to the bottom. The iteration may not return all the values
	// correctly if the stack is mutated during iteration.
	// This will not remove any values from the stack.
	Iterate() iterator.Iterator[T]

	// PopAll will pop and yield the values from the stack until
	// the stack is empty.
	PopAll() iterator.Iterator[T]

	// Pop will remove one value from the top of te stack and return it.
	// If the stack is empty, this will return the zero T value.
	Pop() T

	// Peek will return the top value on the stack without removing it.
	// If the stack is empty, this will return the zero T value.
	Peek() T

	// PeekRef will return the pointer to the top value on the stack without
	// removing it. This pointer is only valid while the value is in the stack
	// so do not hold onto the pointer. This is only for quick updates to
	// the top value without requiring a pop and push to change the value.
	// If the stack is empty, this will return nil.
	PeekRef() *T

	// PushOne will push a single value onto the top of the stack.
	// Returns this stack so calls can be chained.
	PushOne(value T) Stack[T]

	// Push will put these values into the stack in reverse order so that
	// the next pop will get the first value from the parameters first.
	//
	// The reverse order means that `Push(a, b)` will first pop `a` then `b`,
	// where as `PushOne(a).PushOne(b)` will first pop `b` then `a` in normal order
	// of a stack where last in is first out.
	//
	// Returns this stack so calls can be chained.
	Push(values ...T) Stack[T]

	// PushSeq will put the values into the stack in reverse order such that
	// the next pop will get the first value that was read from the sequence.
	// Returns this stack so calls can be chained.
	//
	// This modifies the stack while reading the iterator so do not modify
	// this stack during iteration. For example do not do something as silly
	// as `s.PushSeq(s.PopAll())` since that will corrupt the stack.
	PushSeq(s iterator.Iterator[T]) Stack[T]
}

const allocateSize = 8

type node[T any] struct {
	value T
	prev  *node[T]
}

type stackImp[T any] struct {
	zero      T
	count     int
	top       *node[T]
	tombCount int
	tombs     *node[T]
}

func New[T any]() Stack[T] {
	return &stackImp[T]{}
}

func NewWithCap[T any](count int) Stack[T] {
	return &stackImp[T]{
		tombs:     allocateNodes[T](count, nil),
		tombCount: count,
	}
}

func (s *stackImp[T]) Count() int    { return s.count }
func (s *stackImp[T]) Empty() bool   { return s.top == nil }
func (s *stackImp[T]) Capacity() int { return s.count + s.tombCount }

func (s *stackImp[T]) Grow(capacity int) Stack[T] {
	s.grow(capacity - s.count)
	return s
}

func (s *stackImp[T]) grow(totalTombCount int) {
	if grow := totalTombCount - s.tombCount; grow > 0 {
		if mod := grow % allocateSize; mod > 0 {
			grow += allocateSize - mod
		}
		s.tombs = allocateNodes(grow, s.tombs)
		s.tombCount += grow
	}
}

func (s *stackImp[T]) Trim() Stack[T] {
	s.tombs = nil
	s.tombCount = 0
	if s.count > 0 {
		top := allocateNodes[T](s.count, nil)
		src, dest := s.top, top
		for range s.count {
			dest.value = src.value
			src = src.prev
			dest = dest.prev
		}
		s.top = top
	}
	return s
}

func (s *stackImp[T]) Clear() Stack[T] {
	if s.count <= 0 {
		return s
	}
	// Assert: count > 0
	cur := s.top
	cur.value = s.zero
	for cur.prev != nil {
		cur = cur.prev
		cur.value = s.zero
	}
	cur.prev = s.tombs
	s.tombs = s.top
	s.tombCount += s.count
	s.count = 0
	s.top = nil
	return s
}

func (s *stackImp[T]) Iterate() iterator.Iterator[T] {
	return func(yield func(T) bool) {
		for n := s.top; n != nil; n = n.prev {
			if !yield(n.value) {
				return
			}
		}
	}
}

func (s *stackImp[T]) PopAll() iterator.Iterator[T] {
	return func(yield func(T) bool) {
		for !s.Empty() {
			if !yield(s.Pop()) {
				return
			}
		}
	}
}

func allocateNodes[T any](count int, prev *node[T]) *node[T] {
	if count <= 0 {
		return prev
	}
	nodes := make([]node[T], count)
	nodes[0].prev = prev
	for i := 1; i < count; i++ {
		nodes[i].prev = &nodes[i-1]
	}
	return &nodes[count-1]
}

func (s *stackImp[T]) Pop() T {
	if s.top == nil {
		return s.zero
	}
	n := s.top
	value := n.value
	s.top = n.prev
	s.count--
	n.value = s.zero
	n.prev = s.tombs
	s.tombs = n
	s.tombCount++
	return value
}

func (s *stackImp[T]) Peek() T {
	if s.top == nil {
		return s.zero
	}
	return s.top.value
}

func (s *stackImp[T]) PeekRef() *T {
	if s.top == nil {
		return nil
	}
	return &s.top.value
}

func (s *stackImp[T]) PushOne(value T) Stack[T] {
	if s.tombs == nil {
		s.tombs = allocateNodes[T](allocateSize, nil)
		s.tombCount = allocateSize
	}
	n := s.tombs
	s.tombs = n.prev
	s.tombCount--
	n.value = value
	n.prev = s.top
	s.top = n
	s.count++
	return s
}

func (s *stackImp[T]) Push(values ...T) Stack[T] {
	count := len(values)
	if count <= 0 {
		return s
	}
	s.grow(count)
	// Asserts: count > 0, tomb count >= count
	cur := s.tombs
	var last *node[T]
	for _, v := range values {
		last = cur
		cur.value = v
		cur = cur.prev
	}
	last.prev = s.top
	s.top = s.tombs
	s.tombs = cur
	s.tombCount -= count
	s.count += count
	return s
}

func (s *stackImp[T]) PushSeq(it iterator.Iterator[T]) Stack[T] {
	if s.tombs == nil {
		s.tombs = allocateNodes[T](allocateSize, nil)
		s.tombCount += allocateSize
	}
	cur := s.tombs
	var last *node[T]
	count := 0
	for v := range it {
		if cur == nil {
			cur = allocateNodes[T](allocateSize, nil)
			s.tombCount += allocateSize
			last.prev = cur
		}
		last = cur
		cur.value = v
		count++
		cur = cur.prev
	}
	if count <= 0 {
		return s
	}
	last.prev = s.top
	s.top = s.tombs
	s.tombs = cur
	s.tombCount -= count
	s.count += count
	return s
}
