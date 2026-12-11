package blockMerger

import (
	"github.com/Grant-Nelson/Gozer/avail/faults"
	"github.com/Grant-Nelson/Gozer/avail/logger"
	"github.com/Grant-Nelson/Gozer/compiler/modeler/remods"
	"github.com/Grant-Nelson/Gozer/compiler/project"
)

type Config struct {
	// Logger is the optional logger to write logs out to.
	// If nil, then no logs will be written.
	Logger *logger.Logger

	// ErrGroup is optional to collect multiple errors before
	// failing, or nil to fail on the first error.
	ErrGroup *faults.ErrGroup
}

func New(cfg *Config) *BlockMerger {
	if cfg == nil {
		cfg = &Config{}
	}
	return &BlockMerger{
		logger:   cfg.Logger,
		errGroup: cfg.ErrGroup,
	}
}

type BlockMerger struct {
	logger   *logger.Logger
	errGroup *faults.ErrGroup
}

var _ remods.Remodeler = (*BlockMerger)(nil)

func (bm *BlockMerger) Remodel(pkg *project.Package) (con bool, err error) {
	defer bm.errGroup.Recover(&err)
	m := blkMerger{
		logger:   bm.logger,
		errGroup: bm.errGroup,
		pkg:      pkg,
	}
	m.merge()
	return true, bm.errGroup.FullOrNil()
}

type blkMerger struct {
	logger   *logger.Logger
	errGroup *faults.ErrGroup
	pkg      *project.Package
}

func (m *blkMerger) merge() {
	// TODO: Implement
}
