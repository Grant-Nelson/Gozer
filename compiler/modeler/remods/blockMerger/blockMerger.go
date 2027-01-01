package blockMerger

import (
	"fmt"
	"go/types"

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
	for fn := range pkg.Ir.AllFunc() {
		m.remodelFunc(fn)
	}
	return true, bm.errGroup.FullOrNil()
}

type blkMerger struct {
	logger   *logger.Logger
	errGroup *faults.ErrGroup
	pkg      *project.Package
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

// allPriorsAreGotos checks that all prior are simple goto jumps and
// not a send, receive, call, etc returns.
func allPriorsAreGotos(blk *ir.Block) bool {
	for _, p := range blk.Prior {
		if _, ok := p.(*ir.GotoBlockStmt); !ok {
			return false
		}
	}
	return true
}

func (m *blkMerger) mergeReturn(fn *ir.FuncDef, blk *ir.Block) bool {
	if len(blk.Prior) <= 1 || len(blk.Follow) > 0 {
		// If this only has one prior and it is possible to be merged then
		// it will be handled by a single follow jump.
		// If this has any follows, it can't end in a return.
		return false
	}

	if !allPriorsAreGotos(blk) {
		// All priors must be gotos so that they can be replaced
		// without changing the program.
		return false
	}

	// TODO: Evaluate the return to make sure there aren't too many operations
	// or any operations that would cause problems when copied.

	high := len(blk.Body) - 1
	assert.Geq(high, 0)
	ret, ok := blk.Body[high].(*ir.ReturnStmt)
	if !ok {
		return false
	}

	localOrder := []*ir.LocalDef{}
	phiMap := map[*ir.LocalDef]*ir.PhiExpr{}
	for _, s := range blk.Body[:high] {
		phi, local, ok := ir.IsInstructionFor[*ir.PhiExpr](s)
		if !ok {
			return false
		}
		localOrder = append(localOrder, local)
		phiMap[local] = phi
	}

	firstPhis := []*ir.LocalDef{}
	// TODO: Populate `firstPhis` with any phi that have to be done in a
	// specific order that is different from the order called in the return.
	// Assume left to right order of operations when getting results.

	for i, flow := range blk.Prior {
		m.mergeReturnPrior(i, flow.(*ir.GotoBlockStmt), ret, firstPhis, phiMap)
	}

	// Remove the block from the function.
	blk.Prior = nil
	assert.True(fn.Remove(blk))
	return true
}

func (m *blkMerger) mergeReturnPrior(index int, gotoStmt *ir.GotoBlockStmt,
	ret *ir.ReturnStmt, firstPhis []*ir.LocalDef, phiMap map[*ir.LocalDef]*ir.PhiExpr) {
	fromBlk := gotoStmt.From()
	instructions := []ir.Stmt{}
	c := ir.NewCloner()

	// Create any phi replacements that have to be done in a specific order.
	localPhiMap := map[*ir.PhiExpr]*ir.LocalDef{}
	for _, def := range firstPhis {
		phi := phiMap[def]
		v2 := def.VarObj
		// TODO: Need to create a new name better.
		name2 := fmt.Sprintf("%s_%d", v2.Name(), index)
		def2 := &ir.LocalDef{
			Comment:  def.Comment,
			VarObj:   types.NewVar(v2.Pos(), v2.Pkg(), name2, v2.Type()),
			Value:    phi.Values[index],
			Readonly: true,
		}
		localPhiMap[phi] = def2
		instructions = append(instructions, def2)
	}

	// Walk return and find the phi that need to be replaced during clone.
	for n := range ir.WalkNodes(ret) {
		if localRef, ok := n.(*ir.LocalRef); ok {
			if phi, ok := phiMap[localRef.Def]; ok {
				if def2, ok := localPhiMap[phi]; ok {
					c.Lookup[n] = def2
				} else {
					c.Lookup[n] = phi.Values[index]
				}
			}
		}
	}

	// Create the clone of the return.
	instructions = append(instructions, c.Clone(ret))

	// Replace the goto with the new return.
	assert.True(ir.Replace(fromBlk, gotoStmt, instructions...))

	// Remove the goto from the follow list.
	assert.True(fromBlk.RemoveFollow(gotoStmt))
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
