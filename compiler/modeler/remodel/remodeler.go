package remodel

import "github.com/Grant-Nelson/Gozer/compiler/project"

// Remodeler is a tool for remodeling parts of a project's packages
// to migrate the package into the shape needed for the target language.
type Remodeler interface {
	// Remodel transforms the shape of the given package. This can be called
	// asynchronously to parallelize package remodeling.
	//
	// If this returns true, the remodel of this package will continue,
	// otherwise the remodel of this package will skip all following remodelers.
	Remodel(pkg *project.Package) (bool, error)
}
