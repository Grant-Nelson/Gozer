package ssaBuilder

import (
	"github.com/Grant-Nelson/Gozer/avail/faults"
	"github.com/Grant-Nelson/Gozer/compiler/modeler/remodel"
	"github.com/Grant-Nelson/Gozer/compiler/project"
)

type Config struct {
	// ErrGroup is used to collect multiple errors.
	ErrGroup *faults.ErrGroup
}

func New(cfg *Config) *SsaBuilder {
	if cfg == nil {
		cfg = &Config{}
	}
	return &SsaBuilder{errGroup: cfg.ErrGroup}
}

var _ remodel.Remodeler = (*SsaBuilder)(nil)

type SsaBuilder struct {
	errGroup *faults.ErrGroup
}

func (sb *SsaBuilder) Remodel(pkg *project.Package) (con bool, err error) {
	defer sb.errGroup.Recover(&err)
	pkg.Ssa.Build()
	return true, sb.errGroup.FullOrNil()
}
