// ternaryMaker will convert simple if-statements and other conditional
// switches to a ternary node. This will reduce the complexity of the resulting
// output by removing blocks or simplifying toa simple if-statement.
//
// Example return in an if-statement:
//
//	if (ref var cond bool) {
//	  return ref var b int
//	} else {
//	  return ref var a int
//	}
//	---------------------
//	return ref var cond bool ? ref var b int : ref var a int
//
// Example phi switch from the same block:
//
//	if (ref var cond bool) {
//	  goto X
//	} else {
//	  goto X
//	}
//	...
//	block X () {
//	  readonly var t0 int = Φ{ref var a int, ref var b int}
//	---------------------
//	readonly var t0 int = ref var cond bool ? ref var b int : ref var a int
//
// There are likely other forms. Even if the target language doesn't support
// ternary operations, this can still be used to produce simpler output.
// This can also create ternaries with tuples when multiple values can be
// pushed through a ternary together, or there are consecutive ternaries
// with the same conditional.
package ternaryMaker

import (
	"github.com/Grant-Nelson/Gozer/avail/faults"
	"github.com/Grant-Nelson/Gozer/avail/logger"
	"github.com/Grant-Nelson/Gozer/compiler/ir"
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

func New(cfg *Config) *TernaryMaker {
	if cfg == nil {
		cfg = &Config{}
	}
	return &TernaryMaker{
		logger:   cfg.Logger,
		errGroup: cfg.ErrGroup,
	}
}

type TernaryMaker struct {
	logger   *logger.Logger
	errGroup *faults.ErrGroup
}

func (c *TernaryMaker) Remodel(pkg *project.Package) (con bool, err error) {
	defer c.errGroup.Recover(&err)
	for _, fn := range pkg.Ir.Funcs {
		t := &tern{
			logger:   c.logger,
			errGroup: c.errGroup,
			pkg:      pkg,
			fn:       fn,
		}
		t.remodelFunc()
	}
	return true, c.errGroup.FullOrNil()
}

type tern struct {
	logger   *logger.Logger
	errGroup *faults.ErrGroup
	pkg      *project.Package
	fn       *ir.FuncDef
}

func (t *tern) remodelFunc() {
	changed := true
	for changed {
		changed = t.goElseGo()
		changed = t.retElseRet() || changed
		changed = t.mergeTernaries() || changed
	}
}

// goElseGo checks for an if-statement where both the then-body and
// else-body are goto statements that jump to the same location.
//
//	if (ref var cond bool) { goto X } else { goto X }
func (t *tern) goElseGo() bool {

	// TODO: Implement

	return false
}

// retElseRet checks for an if-statement where both the then-body and
// else-body are return statements.
//
//	if (ref var cond bool) { return } else { return }
func (t *tern) retElseRet() bool {

	// TODO: Implement

	return false
}

// mergeTernaries will find to adjacent ternaries with identical (or inverted)
// conditionals and merge them using tuples into one ternary.
// The conditional may not have side effects otherwise two or
// more effects would be reduced to one.
//
// This will handle reduction of ternaries if the following ternary uses the
// value set by the prior ternary. For example:
//
//	x = cond ? a : b;
//	y = cond ? x - 1 : x + 1;
//	---------------------
//	y = cond ? a - 1 : b + 1;
func (t *tern) mergeTernaries() bool {

	// TODO: Implement

	return false
}

// TODO: What if a value assignment ternary is next
// to a return ternary with the same conditional?
