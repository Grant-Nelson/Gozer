package blockMerger

import (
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
		change = m.mergeSingleGoto(fn) || change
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
	if len(blk.Prior) <= 1 || len(blk.Follow) > 0 {
		// If this only has one prior and it is possible to be merged then
		// it will be handled by a single follow jump.
		// If this has any follows, it can't end in a return.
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

	phis := []*ir.PhiExpr{}
	phiMap := map[ir.Expr]*ir.PhiExpr{}
	for _, s := range blk.Body[:high] {
		phi, local, ok := isInstForExpr[*ir.PhiExpr](s)
		if !ok {
			return false
		}
		phis = append(phis, phi)
		phiMap[local] = phi
	}

	for i, flow := range blk.Prior {
		m.mergeReturnPrior(i, flow.(*ir.GotoBlockStmt), ret, phis, phiMap)
	}

	// Remove the block from the function.
	blk.Prior = nil
	assert.True(fn.Remove(blk))
	return true
}

func (m *blkMerger) mergeReturnPrior(index int, gotoStmt *ir.GotoBlockStmt,
	ret *ir.ReturnStmt, phis []*ir.PhiExpr, phiMap map[ir.Expr]*ir.PhiExpr) {
	fromBlk := gotoStmt.From()
	ret2 := &ir.ReturnStmt{
		ReturnPos: ret.ReturnPos,
		FromBlock: fromBlk,
		Results:   make([]ir.Expr, len(ret.Results)),
	}

	// TODO: Need to ensure that the phi are used in the correct order since
	//       a return like `return x, y` may require `y` to be calculated
	//       before `x` or opposite order, so we need to match the phi order.
	// Assume left to right order of operations when getting results.
	_ = phis

	for i, r := range ret.Results {
		if phi, ok := phiMap[r]; ok {
			ret2.Results[i] = phi.Values[index]
		} else {
			ret2.Results[i] = r
		}
	}

	// Replace the goto with the new return.
	assert.True(ir.Replace(fromBlk, gotoStmt, ret2))

	// Remove the goto from the follow list.
	assert.True(fromBlk.RemoveFollow(gotoStmt))
}

func isInstForExpr[T ir.Expr](s ir.Stmt) (T, *ir.LocalDef, bool) {
	if local, ok := s.(*ir.LocalDef); ok {
		e, ok := local.Value.(T)
		return e, local, ok
	}
	var zero T
	return zero, nil, false
}

func (m *blkMerger) mergeSingleGoto(fn *ir.FuncDef) bool {
	changed, found := false, true
	for found {
		found = false
		for _, blk := range fn.Blocks {
			if m.mergeSinglePriorGoto(fn, blk) {
				found = true
				changed = true
				break
			}
		}
	}
	return changed
}

func (m *blkMerger) mergeSinglePriorGoto(fn *ir.FuncDef, blk *ir.Block) bool {
	if len(blk.Prior) != 1 {
		// May only do this merge if there is one and only one prior.
		return false
	}

	gotoStmt, ok := blk.Prior[0].(*ir.GotoBlockStmt)
	if !ok {
		// If not a goto, this can not be compressed.
		return false
	}

	// Move the other block's body into where the goto is.
	fromBlk := gotoStmt.From()
	assert.True(ir.Replace(fromBlk, gotoStmt, blk.Body...))

	// Replace the follow list to match the block being removed.
	fromBlk.Follow = blk.Follow
	for _, f := range fromBlk.Follow {
		f.SetFrom(fromBlk)
	}

	// Remove the block from the function.
	blk.Follow = nil
	blk.Prior = nil
	assert.True(fn.Remove(blk))
	return true
}
