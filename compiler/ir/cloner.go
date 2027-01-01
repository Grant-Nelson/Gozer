package ir

type Cloner struct {
	Lookup map[Node]Node
}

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
	s2 := make(S, count)
	for i, n := range s {
		s2[i] = c.Clone(n)
	}
	return s2
}

// Copy will return the given node, unless there is a replacement
// for that node found in the `Lookup` map, then that replacement
// will be returned.
// If the `Lookup` map does not contain an entry, none will be added.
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
// Capacity will not be preserved and an empty slice will return a nil slice.
func (c *Cloner) CopySlice[T NodeConstraint, S ~[]T](s S) S {
	count := len(s)
	if count <= 0 {
		return nil
	}
	s2 := make(S, count)
	for i, n := range s {
		s2[i] = c.Copy(n)
	}
	return s2
}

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
