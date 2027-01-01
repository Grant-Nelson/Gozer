package ir

type Cloner struct {
	Lookup      map[Node]Node
	SliceLookup map[Node][]Node
}

func NewCloner() *Cloner {
	return &Cloner{
		Lookup:      map[Node]Node{},
		SliceLookup: map[Node][]Node{},
	}
}

// Clone will create a deep copy of the given node by calling
// the node's `Clone` method.
//
// If the `Lookup` map contains an entry, the node from `Lookup` will be used
// without calling the `Clone` method. If no `Lookup` entry exists,
// an entry is added to the `Lookup` that will return the clone whenever
// the original node is cloned or copied.
func (c *Cloner) Clone[T NodeConstraint](n T) T {
	var zero T
	if n == zero {
		return zero
	}
	if n2, ok := c.Lookup[n]; ok {
		return n2.(T)
	}
	n2 := n.Clone(c)
	c.Lookup[n] = n2
	return n2.(T)
}

// CloneSlice will create a copy of the given slice by
// running `Clone` for each element of the slice.
// Capacity will not be preserved and an empty slice will return a nil slice.
func (c *Cloner) CloneSlice[T NodeConstraint, S ~[]T](s S) S {
	count := len(s)
	if count <= 0 {
		return nil
	}
	s2 := make(S, 0, count)
	for _, n := range s {
		if ns, ok := c.SliceLookup[n]; ok {
			for _, n2 := range ns {
				s2 = append(s2, n2.(T))
			}
		} else {
			s2 = append(s2, c.Clone(n))
		}
	}
	return s2
}

// Copy will return the given node, unless there is a replacement
// for that node found in the `Lookup` map, then that replacement
// will be returned.
// If the `Lookup` map does not contain an entry, no lookup will be added.
func (c *Cloner) Copy[T NodeConstraint](n T) T {
	var zero T
	if n == zero {
		return zero
	}
	if n2, ok := c.Lookup[n]; ok {
		return n2.(T)
	}
	return n
}

// CopySlice will create a copy of the given slice by
// running `Copy` for each element of the slice.
//
// Capacity will not be preserved and an empty slice will return a nil slice.
// If there is a `SliceLookup` entry for any node in the slice, the node is
// replaced by the slice of nodes from `SliceLookup` instead of a copy being used.
func (c *Cloner) CopySlice[T NodeConstraint, S ~[]T](s S) S {
	count := len(s)
	if count <= 0 {
		return nil
	}
	s2 := make(S, 0, count)
	for _, n := range s {
		if ns, ok := c.SliceLookup[n]; ok {
			for _, n2 := range ns {
				s2 = append(s2, n2.(T))
			}
		} else {
			s2 = append(s2, c.Copy(n))
		}
	}
	return s2
}

// ShallowCopy will make a copy of the type via a dereferencing the pointer,
// making a new variable thus using the default copy, and returning a
// pointer to that variable. All values are copied over as is including
// pointers such that all pointers will continue to point to the same values.
//
// If there is a `Lookup` entry for the node being shallow copied,
// that node from `Lookup` is returned instead without that node being copied.
func (c *Cloner) ShallowCopy[
	T any,
	P interface {
		~*T
		Node
	},
](n P) P {
	if n == nil {
		return n
	}
	if n2, ok := c.Lookup[n]; ok {
		return n2.(P)
	}
	v := *n
	n2 := P(&v)
	c.Lookup[n] = n2
	return n2
}
