package converter

import (
	"go/ast"
	"strconv"
	"strings"

	"github.com/Grant-Nelson/Gozer/avail/astTools"
	"github.com/Grant-Nelson/Gozer/avail/faults"
	"github.com/Grant-Nelson/Gozer/compiler/ir"
	"github.com/Grant-Nelson/Gozer/compiler/ir/enums/directiveFlag"
)

// FromCommentGroup reads directives out of the comment group.
func (c *converter) FromCommentGroup(cg *ast.CommentGroup) []ir.Directive {
	ds := []ir.Directive{}
	for d := range astTools.Directives(cg) {
		if dt := c.FromDirective(d); dt != nil {
			ds = append(ds, dt)
		}
	}
	return ds
}

func (c *converter) FromDirective(d *ast.Directive) ir.Directive {
	switch d.Tool {
	case `line`:
		// Ignore
		return nil
	case `go`:
		return c.fromGoDirective(d)
	case `gozer`:
		return c.fromGozerDirective(d)
	case `extern`:
		// TODO: Look into leveraging or add to ignored directives
		// See https://go.dev/doc/comment#directives
		return nil
	case `export`:
		// TODO: Look into leveraging or add to ignored directives
		// See https://go.dev/doc/comment#directives
		return nil
	default:
		c.addFault(faults.New(`unexpected directive`).
			With(`pos`, c.pos(d.Pos())).
			With(`tool`, d.Tool).
			With(`name`, d.Name).
			With(`args`, d.Args))
		return nil
	}
}

func (c *converter) fromGoDirective(d *ast.Directive) ir.Directive {
	switch d.Name {
	case `generate`, `build`, `noescape`, `uintptrescapes`:
		// Ignore
		return nil
	case `linkname`:
		return c.fromLinkName(d)
	case `nosplit`:
		return c.fromFlagDirective(d, directiveFlag.Atomic)
	case `norace`:
		return c.fromFlagDirective(d, directiveFlag.NoRace)
	case `noinline`:
		return c.fromFlagDirective(d, directiveFlag.NoInline)
	case `wasmimport`:
		// TODO: Look into leveraging or add to ignored directives
		// See https://pkg.go.dev/cmd/compile
		return nil
	case `wasmexport`:
		// TODO: Look into leveraging or add to ignored directives
		// See https://pkg.go.dev/cmd/compile
		return nil
	default:
		c.addFault(faults.New(`unexpected go directive`).
			With(`pos`, c.pos(d.Pos())).
			With(`name`, d.Name).
			With(`args`, d.Args))
		return nil
	}
}

func (c *converter) fromGozerDirective(d *ast.Directive) ir.Directive {
	switch d.Name {
	case `add`, `delete`, `deleteAll`, `replace`, `replaceSig`, `rename`, `replaceRecv`, `ignore`:
		// Ignore any remaining augmenter directives
		return nil
	case `atomic`:
		return c.fromFlagDirective(d, directiveFlag.Atomic)
	default:
		c.addFault(faults.New(`unexpected gozer directive`).
			With(`pos`, c.pos(d.Pos())).
			With(`name`, d.Name).
			With(`args`, d.Args))
		return nil
	}
}

func (c *converter) fromLinkName(d *ast.Directive) ir.Directive {
	args, err := d.ParseArgs()
	if err != nil {
		c.addFault(faults.New(`unexpected go:linkname directive arguments`, err).
			With(`pos`, c.pos(d.Pos())).
			With(`args`, d.Args))
		return nil
	}
	if len(args) != 1 && len(args) != 2 {
		c.addFault(faults.New(`expected go:linkname directive to have one or two arguments`).
			With(`pos`, c.pos(d.Pos())).
			With(`count`, len(args)).
			With(`args`, d.Args))
		return nil
	}

	ln := &ir.LinkName{
		LinkPos:   d.Pos(),
		LocalName: args[0].Arg,
	}
	if len(args) == 2 {
		remote := args[1].Arg
		if path, name, ok := strings.CutLast(remote, `.`); ok {
			ln.RemotePath = path
			ln.RemoteName = name
		} else {
			ln.RemoteName = remote
		}
	}
	return ln
}

func (c *converter) fromFlagDirective(d *ast.Directive, flag directiveFlag.DirectiveFlag) ir.Directive {
	value := true
	if len(d.Args) > 0 {
		var err error
		value, err = strconv.ParseBool(d.Args)
		if err != nil {
			c.addFault(faults.New(`expected flag directive to have zero or one boolean arguments`).
				With(`pos`, c.pos(d.Pos())).
				With(`tool`, d.Tool).
				With(`name`, d.Name).
				With(`args`, d.Args))
			return nil
		}
	}
	return &ir.FlagDirective{
		FlagPos: d.Pos(),
		Flag:    flag,
		Value:   value,
	}
}
