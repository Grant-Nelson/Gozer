package modeler

import (
	"slices"

	"github.com/Grant-Nelson/Gozer/avail/faults"
	"github.com/Grant-Nelson/Gozer/avail/logger"
	"github.com/Grant-Nelson/Gozer/compiler/modeler/remodel"
	"github.com/Grant-Nelson/Gozer/compiler/project"
	"github.com/Grant-Nelson/Gozer/compiler/project/enums/buildState"
)

type Config struct {
	// Logger to log verbose messages with. Has no affect if verbose was false.
	Logger *logger.Logger

	// ErrGroup is the collector to handle multiple errors.
	ErrGroup *faults.ErrGroup

	// Proj is the project of packages to remodel.
	Proj *project.Project

	// Remodelers are the tools to apply to the transformations
	// from the loaded package form into a form needed by the target.
	Remodelers remodel.Group

	// Parallel indicates that the packages should be modelled
	// in parallel when possible based on dependencies.
	// Otherwise, the packages are modelled one at a time in the order
	// that the packages are defined in the project.
	Parallel bool
}

// Model converts the loaded packages in the given configs
// into the form of the package needed for the target code.
func Model(cfg *Config) error {
	m := &modeler{
		logger:     cfg.Logger,
		errGroup:   cfg.ErrGroup,
		remodelers: cfg.Remodelers,
	}
	pr := project.Processor{
		Parallel: cfg.Parallel,
		Packages: slices.Collect(cfg.Proj.UnfinishedPackages()),
		ErrGroup: cfg.ErrGroup,
		Handle:   m.remodelPackage,
	}
	return pr.Process()
}

type modeler struct {
	logger     *logger.Logger
	errGroup   *faults.ErrGroup
	remodelers remodel.Group
}

func (m *modeler) remodelPackage(pkg *project.Package) (err error) {
	defer m.errGroup.Recover(&err)
	m.logger.LogGroup(`Remodelling %q`, pkg.PkgPath())
	defer m.logger.Indent()()
	pkg.State = buildState.Remodelling

	con, err := m.remodelers.Remodel(pkg)
	if err != nil || !con {
		return m.errGroup.Add(err)
	}

	pkg.State = buildState.Remodelled
	return m.errGroup.FullOrNil()
}
