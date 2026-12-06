package astTools

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/packages"
)

func FindNodeByPosInPackage(pkg *packages.Package, p token.Pos) ast.Node {
	for _, f := range pkg.Syntax {
		if n := findNodeByPosInNodeQuick(f, p); n != nil {
			return n
		}
	}
	for _, f := range pkg.Syntax {
		if n := findNodeByPosInNodeFull(f, p); n != nil {
			return n
		}
	}
	return nil
}

func findNodeByPosInNodeQuick(r ast.Node, p token.Pos) ast.Node {
	var found ast.Node
	for n := range Nodes(r) {
		switch {
		case n.Node.Pos() > p:
			return found
		case n.Node.Pos() == p:
			return n.Node
		case n.Node.End() > p:
			found = n.Node
		case n.Node.End() < p:
			n.Skip = true
		}
	}
	return nil
}

func findNodeByPosInNodeFull(r ast.Node, p token.Pos) ast.Node {
	for n := range Nodes(r) {
		if n.Node.Pos() == p {
			return n.Node
		}
	}
	return nil
}
