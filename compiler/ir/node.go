package ir

import "go/token"

// Node represents any part of the IR Tree.
type Node interface {

	// Pos is the position information for the source location
	// this node came from.
	Pos() token.Pos

	// String returns a human-readable text representing the node
	// for debugging and testing. The output must be consistent.
	String() string

	// Clone creates a deep copy of the node and children nodes.
	// Non-children nodes like parents and block references will not
	// be cloned unless the node has already been cloned and/or set
	// in the `Cloner.Lookup` map.
	// Non-nodes, like types, will not be copied.
	//
	// This is not intended to be called directly but is exported so that
	// nodes specific to only one target language can be added from outside
	// this package. Instead, create a `Cloner` and call `Clone` with the
	// node as a parameter.
	Clone(c *Cloner) Node
}
