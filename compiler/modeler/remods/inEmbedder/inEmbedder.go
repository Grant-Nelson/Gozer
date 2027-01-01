// inEmbedder is the instruction embedder.
// It embeds instructions into another instruction when
// doing so will not modify the results of the program but will save
// a variable definition and reference, and produce smaller results.
//
// When some instructions are only used once, the value can be
// moved (embedded) into the other instruction as a node.
//
// For example `x*y + 1` would create two instructions, `t0 = x*y; t1 = t0+1;`.
// `t0` can be embedded into `t1` to make one instruction `t1 = (x*y)+1`.
// This isn't standard SSA instructions, however, this is useful when
// transpiling to a higher level language that does require register
// assignment. It will not embed instructions like function calls to ensure
// call ordering isn't changed.
package inEmbedder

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

func New(cfg *Config) *InstructionEmbedder {
	if cfg == nil {
		cfg = &Config{}
	}
	return &InstructionEmbedder{
		logger:   cfg.Logger,
		errGroup: cfg.ErrGroup,
	}
}

type InstructionEmbedder struct {
	logger   *logger.Logger
	errGroup *faults.ErrGroup
}

var _ remods.Remodeler = (*InstructionEmbedder)(nil)

func (c *InstructionEmbedder) Remodel(pkg *project.Package) (con bool, err error) {
	defer c.errGroup.Recover(&err)
	for fn := range pkg.Ir.AllFunc() {
		remodelFunc(fn)
	}
	return true, c.errGroup.FullOrNil()
}

func remodelFunc(fn *ir.FuncDef) {
	for {
		emb := collectEmbeddableNodes(fn)
		if len(emb) <= 0 {
			return
		}
		replacements := map[ir.Node][]ir.Node{}
		for def, ref := range emb {
			replacements[def] = nil
			replacements[ref] = []ir.Node{def.Value}
		}
		assert.True(ir.ReplaceAll(fn, replacements))
	}
}

func collectEmbeddableNodes(fn *ir.FuncDef) map[*ir.LocalDef]*ir.LocalRef {
	oneRef := map[*ir.LocalDef]*ir.LocalRef{}
	for n := range ir.WalkNodes(fn) {
		if ref, ok := n.(*ir.LocalRef); ok {
			def := ref.Def
			assert.NotNil(def)
			if _, exists := oneRef[def]; !exists && embeddable(def) {
				oneRef[def] = ref
			} else {
				// If not embeddable then set to nil so it isn't checked
				// to see if it is embeddable again.
				// If another reference has created this entry then there
				// is more than one reference. By setting the reference to nil,
				// the fact that there is more than one is preserved.
				oneRef[def] = nil
			}
		}
	}
	// Remove all nil ref entries, so that the only embeddable
	// locals with single references are being returned.
	// Returned with def in a slice to work with ReplaceAll.
	for def, ref := range oneRef {
		if ref == nil {
			delete(oneRef, def)
		}
	}
	return oneRef
}

func embeddable(n *ir.LocalDef) bool {
	// TODO: Need to make sure that this doesn't change the order
	// that instructions are run so that an assignment of a pointer
	// made to the same location as one of the operands being delayed
	// consumption doesn't cause the embedded instruction to output the
	// wrong value.
	// - It seems like we may need to check if the instructions
	//   are consecutive in the same block or if the last instruction in
	//   a block, then in the first instruction in the next block.
	// - We could probably skip things like the instruction doesn't have to
	//   be in the first phi if there are multiple.
	// - It is also possible because of how SSA works, that we may
	//   just have to check for something like a store or assignment
	//   between the instruction and the embedding.

	switch n.Value.(type) {
	case *ir.UnaryExpr, *ir.BinaryExpr, *ir.FieldRef, *ir.LocalRef:
		return true
	}
	return false
}
