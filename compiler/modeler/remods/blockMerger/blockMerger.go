package blockMerger

import (
	"fmt"

	"github.com/Grant-Nelson/Gozer/avail/assert"
	"github.com/Grant-Nelson/Gozer/avail/faults"
	"github.com/Grant-Nelson/Gozer/avail/logger"
	"github.com/Grant-Nelson/Gozer/compiler/ir"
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
	m.remodelFuncGroup(pkg.Ir.Funcs)
	return true, bm.errGroup.FullOrNil()
}

type blkMerger struct {
	logger   *logger.Logger
	errGroup *faults.ErrGroup
	pkg      *project.Package
}

func (m *blkMerger) remodelFuncGroup(fns []*ir.FuncDef) {
	for _, fn := range fns {
		m.remodelFunc(fn)
		m.remodelFuncGroup(fn.AnonFuncs)
	}
}

func (m *blkMerger) remodelFunc(fn *ir.FuncDef) {
	change := true
	for change {
		change = m.mergeSimpleReturns(fn)
		// TODO: Add a single follow jump merger

		// Add more merges here
	}
}

func (m *blkMerger) mergeSimpleReturns(fn *ir.FuncDef) bool {
	changed, found := false, true
	for found {
		found = false
		for _, blk := range fn.Blocks {
			if m.mergeReturn(fn, blk) {
				found = true
				changed = true
				break
			}
		}
	}
	return changed
}

func (m *blkMerger) mergeReturn(fn *ir.FuncDef, blk *ir.Block) bool {
	if len(blk.Prior) <= 1 {
		// If this only has one and it is possible to be merged then
		// it will be handled by a single follow jump.
		return false
	}
	high := len(blk.Body) - 1
	assert.Geq(high, 0)

	// Check that all prior are simple goto jumps and
	// not a send, receive, call, etc returns.
	for _, p := range blk.Prior {
		if _, ok := p.(*ir.GotoBlockStmt); !ok {
			return false
		}
	}

	ret, ok := blk.Body[high].(*ir.ReturnStmt)
	if !ok {
		return false
	}

	phis := map[ir.Expr]*ir.PhiExpr{}
	for _, s := range blk.Body[:high] {
		phi, local, ok := isInstForExpr[*ir.PhiExpr](s)
		if !ok {
			return false
		}
		phis[local] = phi
	}

	for i, flow := range blk.Prior {
		m.mergeReturnPrior(i, flow.(*ir.GotoBlockStmt), ret, phis)
	}

	// TODO: Finish

	return true
}

func (m *blkMerger) mergeReturnPrior(index int, gotoStmt *ir.GotoBlockStmt, ret *ir.ReturnStmt, phis map[ir.Expr]*ir.PhiExpr) {
	ret2 := &ir.ReturnStmt{
		ReturnPos: ret.ReturnPos,
		Results:   make([]ir.Expr, len(ret.Results)),
	}

	for i, r := range ret.Results {
		if phi, ok := phis[r]; ok {
			ret2.Results[i] = phi.Values[index]
		} else {
			ret2.Results[i] = r
		}
	}

	fmt.Printf("replace(in block %d, %s, %s)\n", gotoStmt.From.Index, gotoStmt.String(), ret2.String())

	replaced := ir.Replace(gotoStmt.From, gotoStmt, ret2)
	assert.True(replaced)

	// TODO: Finish

}

func isInstForExpr[T ir.Expr](s ir.Stmt) (T, *ir.LocalDef, bool) {
	if local, ok := s.(*ir.LocalDef); ok {
		e, ok := local.Value.(T)
		return e, local, ok
	}
	var zero T
	return zero, nil, false
}
