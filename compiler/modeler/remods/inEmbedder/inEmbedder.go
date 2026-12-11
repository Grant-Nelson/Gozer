package inEmbedder

import (
	"go/token"

	"golang.org/x/tools/go/ssa"

	"github.com/Grant-Nelson/Gozer/avail/faults"
	"github.com/Grant-Nelson/Gozer/avail/logger"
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

// InstructionEmbedder embeds instructions into another instruction when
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
type InstructionEmbedder struct {
	logger   *logger.Logger
	errGroup *faults.ErrGroup
}

func (c *InstructionEmbedder) Remodel(pkg *project.Package) (con bool, err error) {
	defer c.errGroup.Recover(&err)

	ie := &inEmb{
		logger:   c.logger,
		errGroup: c.errGroup,
		pkg:      pkg,
	}

	// TODO: Remove, just keeps inEmb from being "unused".
	ie.embeddable(nil)
	ie.potentialSideeffect(nil)

	return true, c.errGroup.FullOrNil()
}

type inEmb struct {
	logger   *logger.Logger
	errGroup *faults.ErrGroup
	pkg      *project.Package
}

func (c *inEmb) embeddable(v ssa.Value) bool {
	if v == nil {
		return false
	}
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
	// Since embedding should be moved to optimization, this determination
	// can be left until later.
	if ref := v.Referrers(); ref == nil || len(*ref) != 1 {
		return false
	}
	switch x := v.(type) {
	// Add more as needed
	case *ssa.BinOp, *ssa.FieldAddr:
		return true
	case *ssa.UnOp:
		return x.Op != token.ARROW && !x.CommaOk
	}
	return false
}

func (c *inEmb) potentialSideeffect(in ssa.Instruction) bool {
	if in == nil {
		return false
	}
	// TODO: Implement, include calls, assignments that can fail,
	// slice access or map reads, divide by zero, type casting, and anything
	// that could have a sideeffect including panicking.

	switch x := in.(type) {
	// Add more as needed
	case *ssa.Call:
		return true
	case *ssa.BinOp:
		return x.Op == token.QUO
	}
	return false
}
