package ssaConverter

import (
	"fmt"
	"go/token"
	"go/types"
	"maps"
	"slices"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"

	"github.com/Grant-Nelson/Gozer/avail/assert"
	"github.com/Grant-Nelson/Gozer/avail/faults"
	"github.com/Grant-Nelson/Gozer/avail/iterator"
	"github.com/Grant-Nelson/Gozer/compiler/ir"
)

func ConvertPackage(astPkg *packages.Package, ssaPkg *ssa.Package, errGroup *faults.ErrGroup) (p *ir.Package, err error) {
	defer errGroup.Recover(&err)

	assert.NotNil(astPkg)
	assert.NotNil(ssaPkg)
	assert.NotNil(ssaPkg.Pkg)
	assert.NotNil(ssaPkg.Prog)
	assert.NotNil(ssaPkg.Prog.Fset)

	c := &converter{
		AstPkg:  astPkg,
		SsaPkg:  ssaPkg,
		FileSet: ssaPkg.Prog.Fset,
		Info:    astPkg.TypesInfo,
		Sizes:   astPkg.TypesSizes,
		Errors:  errGroup,
		varObjs: map[ssa.Value]*types.Var{},
	}
	return c.FromPackage(ssaPkg), nil
}

type converter struct {
	AstPkg  *packages.Package
	SsaPkg  *ssa.Package
	FileSet *token.FileSet
	Info    *types.Info
	Sizes   types.Sizes
	Errors  *faults.ErrGroup

	varObjs  map[ssa.Value]*types.Var
	curFunc  *ir.Func
	curBlock *ir.Block
}

func (c *converter) pos(p token.Pos) string {
	return c.FileSet.Position(p).String()
}

func (c *converter) addFault(f *faults.Fault) {
	if c == nil || c.Errors == nil {
		panic(f)
	}
	if err := c.Errors.Add(f); err != nil {
		panic(err)
	}
}

func (c *converter) FromPackage(pkg *ssa.Package) *ir.Package {
	p := &ir.Package{
		Name:    pkg.Pkg.Name(),
		Path:    pkg.Pkg.Path(),
		FileSet: c.FileSet,
		Sizes:   c.Sizes,
	}

	names := slices.Sorted(maps.Keys(pkg.Members))
	for _, name := range names {
		mem := c.FromMember(pkg.Members[name])
		switch mem := mem.(type) {
		case nil:
		case *ir.ConstDef:
			if mem != nil {
				p.Consts = append(p.Consts, mem)
			}
		case *ir.VarDef:
			if mem != nil {
				p.Vars = append(p.Vars, mem)
			}
		case *ir.FuncDef:
			if mem != nil {
				p.Funcs = append(p.Funcs, mem)
			}
		case *ir.TypeDef:
			if mem != nil {
				p.Types = append(p.Types, mem)
			}
		default:
			c.addFault(faults.New(`unexpected AST node type`).
				WithTypeOf(`type`, mem).
				With(`statement`, mem).
				With(`pos`, c.pos(mem.Pos())))
		}
	}

	return p
}

func (c *converter) FromMember(m ssa.Member) ir.Def {
	switch m := m.(type) {
	case *ssa.Function:
		return c.FromFunction(m)
	case *ssa.Global:
		return c.FromGlobal(m)
	case *ssa.NamedConst:
		return c.FromNamedConst(m)
	case *ssa.Type:
		return c.FromType(m)
	default:
		panic(faults.New(`Unexpected Member type`).
			With(`package`, c.SsaPkg.Pkg.Path()).
			WithF(`member`, `%v`, m).
			With(`pos`, c.pos(m.Pos())).
			WithTypeOf(`type`, m))
	}
}

func (c *converter) FromGlobal(g *ssa.Global) *ir.VarDef {
	if g.Object() == nil {
		// TODO: Determine if any of the synthetic methods needs to be kept,
		//       for example, check if test main is synthesized and can be used.
		//       Note that synthetic methods have a nil Object.
		fmt.Printf("Skipping Synthetic Global: %s (%s)\n", g.Name(), c.pos(g.Pos()))
		return nil
	}

	//printMemberTree(g) // TODO: REMOVE
	// TODO: Implement
	fmt.Printf("VarDef: %v\n", g)

	return &ir.VarDef{}
}

func (c *converter) FromNamedConst(nc *ssa.NamedConst) *ir.ConstDef {
	//printMemberTree(nc) // TODO: REMOVE

	// TODO: Implement
	fmt.Printf("ConstDef: %v\n", nc)

	return &ir.ConstDef{}
}

func (c *converter) FromType(t *ssa.Type) *ir.TypeDef {
	//printMemberTree(t) // TODO: REMOVE

	// TODO: Implement
	fmt.Printf("TypeDef: %v\n", t)

	return &ir.TypeDef{}
}

func (c *converter) FromFunction(f *ssa.Function) *ir.FuncDef {
	synthetic := len(f.Synthetic) > 0
	if synthetic {
		// TODO: Determine if any of the synthetic methods needs to be kept,
		//       for example, check if test main is synthesized and can be used.
		//       Note that synthetic methods have a nil Object.
		fmt.Printf("Skipping Synthetic Function: %s\n", f.Synthetic)
		return nil
	}

	printFunctionDebug(f) // TODO: REMOVE
	//printMemberTree(f)    // TODO: REMOVE

	if f.Object() == nil {
		panic(faults.New(`Function had null object`).
			With(`pos`, c.pos(f.Pos())).
			With(`name`, f.Name()))
	}

	obj, isObjFunc := f.Object().(*types.Func)
	if !isObjFunc {
		panic(faults.New(`Function had null object`).
			With(`pos`, c.pos(f.Pos())).
			With(`name`, f.Name()).
			WithTypeOf(`object type`, f.Object()).
			With(`object`, f.Object().String()))
	}

	clear(c.varObjs)
	params := make([]*ir.Param, len(f.Params))
	for i, p := range f.Params {
		// TODO: Determine if the objects can be gotten from the types.Info instead.
		varObj := types.NewVar(p.Pos(), c.SsaPkg.Pkg, p.Name(), p.Type())
		params[i] = &ir.Param{
			ParamObj: varObj,
		}
		c.varObjs[p] = varObj
	}

	// Allocate blocks
	blocks := make([]*ir.Block, len(f.Blocks))
	for i := range f.Blocks {
		blocks[i] = &ir.Block{}
	}

	// Create function
	curFunc := &ir.FuncDef{
		FuncObj: obj,
		Func: &ir.Func{
			FuncPos:   f.Pos(),
			Signature: f.Signature,
			Blocks:    blocks,
			// TODO: Set ReturnBlocks
		},
	}
	c.curFunc = curFunc.Func

	// Pre-populate some block information
	blocks[0].Params = params
	for i, blk := range f.Blocks {
		b := blocks[i]
		b.Index = i
		b.Prior = c.getIrBlocks(blk.Preds)
		b.Follow = c.getIrBlocks(blk.Succs)
	}

	// Populate the block
	for i, blk := range f.Blocks {
		c.FillBlock(blocks[i], blk)
	}

	c.curFunc = nil
	return curFunc
}

func (c *converter) getIrBlocks(blocks []*ssa.BasicBlock) []*ir.Block {
	getIrBlock := func(bb *ssa.BasicBlock) *ir.Block { return c.curFunc.Blocks[bb.Index] }
	return iterator.Iterate(blocks).Select(getIrBlock).ToSlice()
}

func (c *converter) FillBlock(b *ir.Block, blk *ssa.BasicBlock) {
	c.curBlock = b
	body := []ir.Stmt{}
	for _, in := range blk.Instrs {
		if stmt := c.FromInstruction(in); stmt != nil {
			body = append(body, stmt)
		}
	}
	b.Hint = blk.Comment
	b.Body = body
	//b.Params []*Param
	c.curBlock = nil
}

func (c *converter) FromInstruction(in ssa.Instruction) ir.Stmt {
	switch x := in.(type) {
	case ssa.Value:
		return c.FromValueInstruction(x)
	case *ssa.Return:
		return c.FromReturn(x)
	case *ssa.If:
		return c.FromIf(x)
	case *ssa.Jump:
		return c.FromJump(x)
	// TODO: Add more as needed
	default:
		panic(faults.New(`Unexpected instruction type`).
			With(`package`, c.SsaPkg.Pkg.Path()).
			With(`instruction`, in.String()).
			With(`pos`, c.pos(in.Pos())).
			WithTypeOf(`type`, in))
	}
}

func (c *converter) FromReturn(in *ssa.Return) ir.Stmt {
	ops := in.Operands(nil)
	results := make([]ir.Expr, len(ops))
	for i, op := range ops {
		results[i] = c.FromOperand(*op)
	}
	return &ir.ReturnStmt{
		ReturnPos: in.Pos(),
		Results:   results,
	}
}

func (c *converter) FromIf(i *ssa.If) ir.Stmt {
	succs := c.curBlock.Follow
	if len(succs) != 2 {
		panic(faults.New(`Unexpected number of successors in ssa.If`).
			With(`package`, c.SsaPkg.Pkg.Path()).
			With(`instruction`, i.String()).
			With(`pos`, c.pos(i.Pos())).
			With(`count`, succs))
	}

	return &ir.IfStmt{
		IfPos: i.Pos(),
		Cond:  c.FromOperand(i.Cond),
		Body: []ir.Stmt{
			&ir.GotoBlockStmt{
				SrcPos: i.Pos(),
				Block:  &ir.BlockRef{Block: succs[0]},
			},
		},
		Else: []ir.Stmt{
			&ir.GotoBlockStmt{
				SrcPos: i.Pos(),
				Block:  &ir.BlockRef{Block: succs[1]},
			},
		},
	}
}

func (c *converter) FromJump(j *ssa.Jump) ir.Stmt {
	succs := c.curBlock.Follow
	if len(succs) != 1 {
		panic(faults.New(`Unexpected number of successors in ssa.Jump`).
			With(`package`, c.SsaPkg.Pkg.Path()).
			With(`instruction`, j.String()).
			With(`pos`, c.pos(j.Pos())).
			With(`count`, succs))
	}

	return &ir.GotoBlockStmt{
		SrcPos: j.Pos(),
		Block:  &ir.BlockRef{Block: succs[0]},
	}
}

func (c *converter) FromValueInstruction(v ssa.Value) ir.Stmt {
	if embeddable(v) {
		return nil
	}
	expr := c.FromValue(v)
	if expr == nil {
		return expr
	}
	varObj := types.NewVar(v.Pos(), c.SsaPkg.Pkg, v.Name(), v.Type())
	c.varObjs[v] = varObj
	return &ir.VarDef{
		VarObj: varObj,
		Value:  expr,
	}
}

func (c *converter) FromValue(v ssa.Value) ir.Expr {
	switch x := v.(type) {
	case *ssa.BinOp:
		return c.FromBinOp(x)
	case *ssa.Phi:
		return c.FromPhi(x)
	// Add more as needed
	default:
		panic(faults.New(`Unexpected value type`).
			With(`package`, c.SsaPkg.Pkg.Path()).
			With(`instruction`, v.String()).
			With(`pos`, c.pos(v.Pos())).
			WithTypeOf(`type`, v))
	}
}

func (c *converter) FromBinOp(in *ssa.BinOp) ir.Expr {
	return &ir.BinaryExpr{
		X:          c.FromOperand(in.X),
		OpPos:      in.Pos(),
		Op:         c.FromBinaryOp(in.Op, in.Pos()),
		Y:          c.FromOperand(in.Y),
		ResultType: in.Type(),
	}
}

func (c *converter) FromPhi(phi *ssa.Phi) ir.Expr {
	blocks := c.getIrBlocks(phi.Block().Preds)
	values := make([]ir.Expr, len(phi.Edges))
	for i, e := range phi.Edges {
		values[i] = c.FromOperand(e)
	}
	return &ir.PhiExpr{
		PhiPos: phi.Pos(),
		Blocks: blocks,
		Values: values,
	}
}

func (c *converter) FromOperand(v ssa.Value) ir.Expr {
	if embeddable(v) {
		return c.FromValue(v)
	}

	if c, ok := v.(*ssa.Const); ok {
		return &ir.BasicLit{
			ValuePos:  c.Pos(),
			ValueType: c.Type(),
			Value:     c.Value,
		}
	}

	if varObj, ok := c.varObjs[v]; ok {
		return &ir.VarRef{
			RefPos: v.Pos(),
			VarObj: varObj,
		}
	}

	panic(faults.New(`Unexpected operand`).
		With(`package`, c.SsaPkg.Pkg.Path()).
		With(`instruction`, v.String()).
		With(`pos`, c.pos(v.Pos())).
		WithTypeOf(`type`, v))
}

func embeddable(v ssa.Value) bool {
	if ref := v.Referrers(); ref == nil || len(*ref) != 1 {
		return false
	}
	switch x := v.(type) {
	case *ssa.BinOp:
		return true
	case *ssa.UnOp:
		return x.Op != token.ARROW && !x.CommaOk
		// Add more as needed
	}
	return false
}

func obstructionInstr(in ssa.Instruction) bool {
	switch x := in.(type) {
	case *ssa.Call, *ssa.Send:
		return true
	case *ssa.UnOp:
		return x.Op == token.ARROW && !x.CommaOk
		// Add more as needed
	}
	return false
}
