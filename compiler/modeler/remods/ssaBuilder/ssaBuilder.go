package ssaBuilder

import (
	"github.com/Grant-Nelson/Gozer/avail/assert"
	"github.com/Grant-Nelson/Gozer/avail/faults"
	"github.com/Grant-Nelson/Gozer/compiler/modeler/remods"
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

var _ remods.Remodeler = (*SsaBuilder)(nil)

type SsaBuilder struct {
	errGroup *faults.ErrGroup
}

func (sb *SsaBuilder) Remodel(pkg *project.Package) (con bool, err error) {
	defer sb.errGroup.Recover(&err)
	assert.NotNil(pkg.Ssa)
	pkg.Ssa.Build()
	return true, sb.errGroup.FullOrNil()
}
