package converter

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"

	"github.com/Grant-Nelson/Gozer/avail/assert"
	"github.com/Grant-Nelson/Gozer/avail/astTools"
	"github.com/Grant-Nelson/Gozer/avail/faults"
	"github.com/Grant-Nelson/Gozer/avail/iterator"
	"github.com/Grant-Nelson/Gozer/avail/logger"
	"github.com/Grant-Nelson/Gozer/compiler/ir"
	"github.com/Grant-Nelson/Gozer/compiler/ir/enums/binaryOp"
	"github.com/Grant-Nelson/Gozer/compiler/ir/enums/unaryOp"
)

type Config struct {
	// AstPkg is the required AST package to use during conversion.
	AstPkg *packages.Package

	// SsaPkg is the required SSA package to convert.
	SsaPkg *ssa.Package

	// Logger is the optional logger to write logs out to.
	// If nil, then no logs will be written.
	Logger *logger.Logger

	// ErrGroup is optional to collect multiple errors before
	// failing, or nil to fail on the first error.
	ErrGroup *faults.ErrGroup

	// DisableEmbedding disables value instruction embedding.
	// When some instructions are only used once, the value can be
	// moved into the other instruction as a node.
	//
	// For example `x*y + 1` would create two instructions, `t0 = x*y; t1 = t0+1;`.
	// `t0` can be embedded into `t1` to make one instruction `t1 = (x*y)+1`.
	// This isn't standard SSA instructions, however, this is useful when
	// transpiling to a higher level language that does require register
	// assignment. It will not embed instructions like function calls to ensure
	// call ordering isn't changed.
	DisableEmbedding bool
}

func ConvertPackage(cfg *Config) (p *ir.Package, err error) {
	defer cfg.ErrGroup.Recover(&err)

	assert.NotNil(cfg)
	assert.NotNil(cfg.AstPkg)
	assert.NotNil(cfg.SsaPkg)
	assert.NotNil(cfg.SsaPkg.Pkg)
	assert.NotNil(cfg.SsaPkg.Prog)
	assert.NotNil(cfg.SsaPkg.Prog.Fset)

	c := &converter{
		AstPkg:  cfg.AstPkg,
		SsaPkg:  cfg.SsaPkg,
		FileSet: cfg.SsaPkg.Prog.Fset,
		Info:    cfg.AstPkg.TypesInfo,
		Sizes:   cfg.AstPkg.TypesSizes,
		Logger:  cfg.Logger,
		Errors:  cfg.ErrGroup,

		DisableEmbedding: cfg.DisableEmbedding,

		globalMap:     map[ssa.Value]*ir.VarDef{},
		namedConstMap: map[*ssa.NamedConst]*ir.ConstDef{},
		typeMap:       map[*ssa.Type]*ir.TypeDef{},
		functionMap:   map[ssa.Value]*ir.FuncDef{},
		commentMap:    map[token.Pos]*ast.CommentGroup{},

		localVar: map[ssa.Value]*ir.VarDef{},
	}
	return c.FromPackage(), nil
}

type converter struct {
	AstPkg  *packages.Package
	SsaPkg  *ssa.Package
	FileSet *token.FileSet
	Info    *types.Info
	Sizes   types.Sizes
	Logger  *logger.Logger
	Errors  *faults.ErrGroup

	DisableEmbedding bool

	irPkg         *ir.Package
	globalMap     map[ssa.Value]*ir.VarDef
	namedConstMap map[*ssa.NamedConst]*ir.ConstDef
	typeMap       map[*ssa.Type]*ir.TypeDef
	functionMap   map[ssa.Value]*ir.FuncDef
	commentMap    map[token.Pos]*ast.CommentGroup

	// For a function
	curFunc  *ir.Func
	localVar map[ssa.Value]*ir.VarDef

	// For a block
	curBlock *ir.Block
	curInstr int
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

func (c *converter) clearPkgData() {
	c.irPkg = nil
	clear(c.globalMap)
	clear(c.namedConstMap)
	clear(c.typeMap)
	clear(c.functionMap)
	clear(c.commentMap)
}

func (c *converter) clearFuncData() {
	c.curFunc = nil
	clear(c.localVar)
}

func (c *converter) prepareComments() {
	for _, f := range c.AstPkg.Syntax {
		for d := range astTools.DeclSpecs(f) {
			c.commentMap[d.Pos()] = d.Comments()
			if d.TypeSpec != nil {
				for f := range astTools.TypeFields(d.TypeSpec) {
					c.commentMap[f.Pos()] = astTools.JoinComments(f.Doc, f.Comment)
				}
			}
		}
	}
}

type objectNode interface {
	Pos() token.Pos
	String() string
	Object() types.Object
}

func (c *converter) GetObject[T types.Object](in objectNode) T {
	if in.Object() == nil {
		panic(faults.New(`Ssa node had null object`).
			With(`pos`, c.pos(in.Pos())).
			With(`node`, in.String()))
	}

	if obj, ok := in.Object().(T); ok {
		return obj
	}

	panic(faults.New(`Ssa node had an unexpected object type`).
		With(`pos`, c.pos(in.Pos())).
		With(`node`, in.String()).
		WithTypeOf(`object type`, in.Object()).
		With(`object`, in.Object().String()).
		WithTypeFor[T](`expected type`))
}

func (c *converter) FromPackage() *ir.Package {
	pkg := c.SsaPkg
	p := &ir.Package{
		Name:    pkg.Pkg.Name(),
		Path:    pkg.Pkg.Path(),
		FileSet: c.FileSet,
		Sizes:   c.Sizes,
	}
	c.clearPkgData()
	defer c.clearPkgData()
	c.irPkg = p
	c.prepareComments()

	names := slices.Sorted(maps.Keys(pkg.Members))
	for _, name := range names {
		c.PrepareMember(pkg.Members[name])
	}
	for _, name := range names {
		c.FillMember(pkg.Members[name])
	}
	return p
}

func (c *converter) PrepareMember(m ssa.Member) {
	switch m := m.(type) {
	case *ssa.Function:
		c.PrepareFunction(m)
	case *ssa.Global:
		c.PrepareGlobal(m)
	case *ssa.NamedConst:
		c.PrepareNamedConst(m)
	case *ssa.Type:
		c.PrepareType(m)
	default:
		panic(faults.New(`Unexpected Member type`).
			With(`package`, c.SsaPkg.Pkg.Path()).
			WithF(`member`, `%v`, m).
			With(`pos`, c.pos(m.Pos())).
			WithTypeOf(`type`, m))
	}
}

func (c *converter) createFuncDefForFunction(f *ssa.Function) *ir.FuncDef {
	if def, ok := c.functionMap[f]; ok {
		return def
	}

	var obj *types.Func
	if f.Object() != nil {
		obj = c.GetObject[*types.Func](f)
	} else {
		// Create synthetic function object
		obj = types.NewFunc(f.Pos(), f.Package().Pkg, f.Name(), f.Signature)
	}

	def := &ir.FuncDef{
		FuncObj: obj,
		Func: &ir.Func{
			FuncPos:   f.Pos(),
			Signature: f.Signature,
		},
	}

	var cg *ast.CommentGroup
	if fd, ok := f.Syntax().(*ast.FuncDecl); ok && fd != nil && fd.Doc != nil {
		cg = fd.Doc
	}
	if cg == nil {
		cg = c.commentMap[f.Pos()]
	}
	if cg != nil {
		def.Comment = strings.TrimSpace(cg.Text())
		def.Directives = c.FromCommentGroup(cg, def)
	}

	c.functionMap[f] = def
	return def
}

func (c *converter) PrepareFunction(f *ssa.Function) {
	if def := c.createFuncDefForFunction(f); def != nil {
		c.irPkg.Funcs = append(c.irPkg.Funcs, def)
	}
}

func (c *converter) PrepareGlobal(g *ssa.Global) {
	var obj *types.Var
	if g.Object() != nil {
		obj = c.GetObject[*types.Var](g)
	} else {
		// Create synthetic global object
		obj = types.NewVar(g.Pos(), g.Package().Pkg, g.Name(), g.Type())
	}

	mem := &ir.VarDef{
		VarObj: obj,
	}

	if cg, ok := c.commentMap[g.Pos()]; ok && cg != nil {
		mem.Comment = strings.TrimSpace(cg.Text())
		mem.Directives = c.FromCommentGroup(cg, mem)
	}

	c.globalMap[g] = mem
	c.irPkg.Vars = append(c.irPkg.Vars, mem)
}

func (c *converter) PrepareNamedConst(nc *ssa.NamedConst) {
	mem := &ir.ConstDef{
		ConstObj: c.GetObject[*types.Const](nc),
	}

	if cg, ok := c.commentMap[nc.Pos()]; ok && cg != nil {
		mem.Comment = strings.TrimSpace(cg.Text())
		mem.Directives = c.FromCommentGroup(cg, mem)
	}

	c.namedConstMap[nc] = mem
	c.irPkg.Consts = append(c.irPkg.Consts, mem)
}

func (c *converter) PrepareType(t *ssa.Type) {
	mem := &ir.TypeDef{
		TypeObj: c.GetObject[*types.TypeName](t),
	}

	if cg, ok := c.commentMap[t.Pos()]; ok && cg != nil {
		mem.Comment = strings.TrimSpace(cg.Text())
		mem.Directives = c.FromCommentGroup(cg, mem)
	}

	c.typeMap[t] = mem
	c.irPkg.Types = append(c.irPkg.Types, mem)

	if named, ok := t.Type().(*types.Named); ok {
		prog := c.SsaPkg.Prog
		for m := range named.Methods() {
			f := prog.FuncValue(m)
			if def := c.createFuncDefForFunction(f); def != nil {
				mem.Methods = append(mem.Methods, def)
			}
		}
	}

	// TODO: Prepare fields
}

func (c *converter) FillMember(m ssa.Member) {
	switch m := m.(type) {
	case *ssa.Function:
		c.FillFunction(m)
	case *ssa.Global:
		c.FillGlobal(m)
	case *ssa.NamedConst:
		c.FillNamedConst(m)
	case *ssa.Type:
		c.FillType(m)
	default:
		panic(faults.New(`Unexpected Member type`).
			With(`package`, c.SsaPkg.Pkg.Path()).
			WithF(`member`, `%v`, m).
			With(`pos`, c.pos(m.Pos())).
			WithTypeOf(`type`, m))
	}
}

func (c *converter) FillGlobal(g *ssa.Global) {
	def, ok := c.globalMap[g]
	if !ok || def == nil {
		return // Member is skipped
	}

	//debug.MemberTree(g) // TODO: REMOVE

	// TODO: Implement
	fmt.Printf("VarDef: %v\n", g)
}

func (c *converter) FillNamedConst(nc *ssa.NamedConst) {
	def, ok := c.namedConstMap[nc]
	if !ok || def == nil {
		return // Member is skipped
	}

	// debug.MemberTree(nc) // TODO: REMOVE

	// TODO: Implement
	fmt.Printf("ConstDef: %v\n", nc)
}

func (c *converter) FillType(t *ssa.Type) {
	def, ok := c.typeMap[t]
	if !ok || def == nil {
		return // Member is skipped
	}

	// Filling methods
	if named, ok := t.Type().(*types.Named); ok {
		prog := c.SsaPkg.Prog
		for m := range named.Methods() {
			f := prog.FuncValue(m)
			c.FillFunction(f)
		}
	}
}

func (c *converter) FillFunction(f *ssa.Function) {
	def, ok := c.functionMap[f]
	if !ok || def == nil {
		return // Member is skipped
	}
	c.clearFuncData()
	defer c.clearFuncData()
	c.curFunc = def.Func

	// debug.Function(f)   // TODO: REMOVE
	// debug.MemberTree(f) // TODO: REMOVE

	// Setup parameters
	params := make([]*ir.VarDef, len(f.Params))
	for i, p := range f.Params {
		// c.AstPkg.TypesInfo
		// TODO: Determine if the objects can be gotten from the types.Info instead.
		varObj := types.NewVar(p.Pos(), c.SsaPkg.Pkg, p.Name(), p.Type())
		param := &ir.VarDef{VarObj: varObj}
		params[i] = param
		c.localVar[p] = param
	}

	// Allocate blocks
	blocks := make([]*ir.Block, len(f.Blocks))
	for i := range f.Blocks {
		blocks[i] = &ir.Block{Index: i}
	}
	def.Func.Blocks = blocks

	// Pre-populate some block information
	blocks[0].Params = params
	for i, blk := range f.Blocks {
		b := blocks[i]
		b.Prior = c.getIrBlocks(blk.Preds)
		b.Follow = c.getIrBlocks(blk.Succs)
	}

	// Prepare the instruction local variables
	for _, blk := range f.Blocks {
		for _, in := range blk.Instrs {
			if v, ok := in.(ssa.Value); ok && !c.embeddable(v) {

				if tp, ok := v.Type().(*types.Tuple); ok && tp.Len() <= 0 {
					continue
				}
				if refs := v.Referrers(); refs == nil || len(*refs) <= 0 {
					continue
				}

				// c.AstPkg.TypesInfo
				// TODO: Determine if the objects can be gotten from the types.Info instead.
				varObj := types.NewVar(v.Pos(), c.SsaPkg.Pkg, v.Name(), v.Type())
				instrVar := &ir.VarDef{VarObj: varObj}
				c.localVar[v] = instrVar
			}
		}
	}

	// Populate the blocks
	for i, blk := range f.Blocks {
		c.FillBlock(blocks[i], blk)
	}

	// TODO: Set def.ReturnBlocks
}

func (c *converter) getIrBlocks(blocks []*ssa.BasicBlock) []*ir.Block {
	getIrBlock := func(bb *ssa.BasicBlock) *ir.Block { return c.curFunc.Blocks[bb.Index] }
	return iterator.Iterate(blocks).Select(getIrBlock).ToSlice()
}

func (c *converter) FillBlock(b *ir.Block, blk *ssa.BasicBlock) {
	c.curBlock = b
	body := []ir.Stmt{}
	for i, in := range blk.Instrs {
		c.curInstr = i
		if stmt := c.FromInstruction(in); stmt != nil {
			body = append(body, stmt)
		}
	}
	b.Hint = blk.Comment
	b.Body = body
	// b.Params []*Param // TODO
	c.curBlock = nil
	c.curInstr = 0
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
	case *ssa.Store:
		return c.FromStore(x)
	case *ssa.Go:
		return c.FromGo(x)
	case *ssa.Defer:
		return c.FromDefer(x)
	case *ssa.Send:
		return c.FromSend(x)
	case *ssa.Panic:
		return c.FromPanic(x)
	case *ssa.RunDefers:
		return c.FromRunDefers(x)
	case *ssa.MapUpdate:
		return c.FromMapUpdate(x)
	// TODO: Add more as needed
	default:
		panic(faults.New(`Unexpected instruction type`).
			With(`package`, c.SsaPkg.Pkg.Path()).
			With(`instruction`, in.String()).
			With(`pos`, c.pos(in.Pos())).
			With(`instr index`, c.curInstr).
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
	follow := c.curBlock.Follow
	if len(follow) != 2 {
		panic(faults.New(`Unexpected number of successors in ssa.If`).
			With(`package`, c.SsaPkg.Pkg.Path()).
			With(`instruction`, i.String()).
			With(`pos`, c.pos(i.Pos())).
			With(`instr index`, c.curInstr).
			With(`count`, follow))
	}

	return &ir.IfStmt{
		IfPos: i.Pos(),
		Cond:  c.FromOperand(i.Cond),
		Body: []ir.Stmt{
			&ir.GotoBlockStmt{
				SrcPos: i.Pos(),
				Block:  &ir.BlockRef{Block: follow[0]},
			},
		},
		Else: []ir.Stmt{
			&ir.GotoBlockStmt{
				SrcPos: i.Pos(),
				Block:  &ir.BlockRef{Block: follow[1]},
			},
		},
	}
}

func (c *converter) FromJump(j *ssa.Jump) ir.Stmt {
	follow := c.curBlock.Follow
	if len(follow) != 1 {
		panic(faults.New(`Unexpected number of successors in ssa.Jump`).
			With(`package`, c.SsaPkg.Pkg.Path()).
			With(`instruction`, j.String()).
			With(`pos`, c.pos(j.Pos())).
			With(`instr index`, c.curInstr).
			With(`count`, follow))
	}

	return &ir.GotoBlockStmt{
		SrcPos: j.Pos(),
		Block:  &ir.BlockRef{Block: follow[0]},
	}
}

func (c *converter) FromStore(s *ssa.Store) ir.Stmt {
	// TODO: Simplify `*&x = v` to `x = v` when Addr is an embedded address.
	return &ir.BinaryExpr{
		X: &ir.UnaryExpr{
			OpPos:      s.Pos(),
			Op:         unaryOp.Dereference,
			X:          c.FromOperand(s.Addr),
			ResultType: s.Val.Type(),
		},
		OpPos:      s.Pos(),
		Op:         binaryOp.Assign,
		Y:          c.FromOperand(s.Val),
		ResultType: s.Val.Type(),
	}
}

func (c *converter) FromGo(g *ssa.Go) ir.Stmt {
	return &ir.GoStmt{
		GoPos: g.Pos(),
		Call:  c.fromCallCommon(&g.Call, g.Pos(), nil),
	}
}

func (c *converter) FromDefer(d *ssa.Defer) ir.Stmt {
	// TODO: Handle d.DeferStack used by range-over-func.
	return &ir.DeferStmt{
		Defer: d.Pos(),
		Call:  c.fromCallCommon(&d.Call, d.Pos(), nil),
	}
}

func (c *converter) FromSend(s *ssa.Send) ir.Stmt {
	return &ir.SendStmt{
		ArrowPos: s.Pos(),
		Chan:     c.FromOperand(s.Chan),
		Value:    c.FromOperand(s.X),
	}
}

func (c *converter) FromPanic(p *ssa.Panic) ir.Stmt {
	// TODO: IR needs a dedicated panic statement to return to schedular.
	return ir.NewBuiltinCall(`panic`, p.Pos(), nil, c.FromOperand(p.X))
}

func (c *converter) FromRunDefers(rd *ssa.RunDefers) ir.Stmt {
	// TODO: IR needs a way to represent running deferred calls before returning.
	return nil
}

func (c *converter) FromMapUpdate(mu *ssa.MapUpdate) ir.Stmt {
	mapType := mu.Map.Type().Underlying().(*types.Map)
	return &ir.BinaryExpr{
		X: &ir.IndexExpr{
			X:          c.FromOperand(mu.Map),
			LeftPos:    mu.Pos(),
			Index:      c.FromOperand(mu.Key),
			ResultType: mapType.Elem(),
		},
		OpPos:      mu.Pos(),
		Op:         binaryOp.Assign,
		Y:          c.FromOperand(mu.Value),
		ResultType: mapType.Elem(),
	}
}

// TODO: Add conversion for ssa.Select here
// TODO: Add conversion for ssa.DebugRef here

func (c *converter) FromValueInstruction(v ssa.Value) ir.Stmt {
	if c.embeddable(v) {
		return nil
	}
	expr := c.FromValue(v)
	if expr == nil {
		return nil
	}

	if tp, ok := expr.Type().(*types.Tuple); ok && tp.Len() <= 0 {
		return expr
	}

	// TODO: Don't define the var if it has an empty tuple type

	varDef := c.localVar[v]
	assert.NilI(varDef.Value)
	varDef.Value = expr
	return varDef
}

func (c *converter) FromValue(v ssa.Value) ir.Expr {
	switch x := v.(type) {
	case *ssa.Builtin:
		return c.FromBuiltin(x)
	case *ssa.BinOp:
		return c.FromBinOp(x)
	case *ssa.Const:
		return c.FromConst(x)
	case *ssa.UnOp:
		return c.FromUnOp(x)
	case *ssa.Phi:
		return c.FromPhi(x)
	case *ssa.Call:
		return c.FromCall(x)
	case *ssa.Function:
		return c.FromFuncRef(x)
	case *ssa.FieldAddr:
		return c.FromFieldAddr(x)
	case *ssa.Alloc:
		return c.FromAlloc(x)
	case *ssa.IndexAddr:
		return c.FromIndexAddr(x)
	case *ssa.Index:
		return c.FromIndex(x)
	case *ssa.Lookup:
		return c.FromLookup(x)
	case *ssa.Extract:
		return c.FromExtract(x)
	case *ssa.MakeMap:
		return c.FromMakeMap(x)
	case *ssa.MakeSlice:
		return c.FromMakeSlice(x)
	case *ssa.MakeChan:
		return c.FromMakeChan(x)
	case *ssa.MakeInterface:
		return c.FromMakeInterface(x)
	case *ssa.ChangeType:
		return c.FromChangeType(x)
	case *ssa.Convert:
		return c.FromConvert(x)
	case *ssa.Slice:
		return c.FromSlice(x)
	case *ssa.TypeAssert:
		return c.FromTypeAssert(x)
	// Add more as needed
	default:
		panic(faults.New(`Unexpected value type`).
			With(`package`, c.SsaPkg.Pkg.Path()).
			With(`instruction`, v.String()).
			With(`pos`, c.pos(v.Pos())).
			With(`instr index`, c.curInstr).
			WithTypeOf(`type`, v))
	}
}

func (c *converter) FromBuiltin(in *ssa.Builtin) ir.Expr {
	return &ir.BuiltinRef{
		RefPos:  in.Pos(),
		Builtin: c.GetObject[*types.Builtin](in),
	}
}

func (c *converter) FromBinOp(in *ssa.BinOp) ir.Expr {
	// TODO: Handle <-channel obstruction

	return &ir.BinaryExpr{
		X:          c.FromOperand(in.X),
		OpPos:      in.Pos(),
		Op:         c.FromBinaryOp(in.Op, in.Pos()),
		Y:          c.FromOperand(in.Y),
		ResultType: in.Type(),
	}
}

func (c *converter) FromConst(in *ssa.Const) ir.Expr {
	return &ir.BasicLit{
		ValuePos:  in.Pos(),
		ValueType: in.Type(),
		Value:     in.Value,
	}
}

func (c *converter) FromUnOp(in *ssa.UnOp) ir.Expr {
	// TODO: If in.X is a FieldAddr or another type of address and this unary
	// is a dereference, then we know (i) in.X is embedded so is only used here,
	// and (ii) we can reduce this to a simple read without getting the address.
	// Although, maybe that should be an optimization that should be applied
	// in a remodel step, similar to how embedding should probably be done
	// later as an optimization step after the SSA nodes have been converted
	// into Gozer's IR.

	return &ir.UnaryExpr{
		X:          c.FromOperand(in.X),
		OpPos:      in.Pos(),
		Op:         c.FromUnaryOp(in.Op, in.Pos()),
		ResultType: in.Type(),
	}
}

func (c *converter) FromPhi(phi *ssa.Phi) ir.Expr {
	blocks := c.getIrBlocks(phi.Block().Preds)
	values := c.FromOperandSlice(phi.Edges)
	return &ir.PhiExpr{
		Hint:   phi.Comment,
		PhiPos: phi.Pos(),
		Blocks: blocks,
		Values: values,
	}
}

func (c *converter) FromCall(call *ssa.Call) ir.Expr {
	// TODO: Finish and set Follow
	return c.fromCallCommon(&call.Call, call.Pos(), call.Type())
}

func (c *converter) fromCallCommon(cc *ssa.CallCommon, pos token.Pos, resultType types.Type) *ir.CallExpr {
	var fun ir.Expr
	if cc.IsInvoke() {
		// TODO: Determine how interface method invocations should be represented.
		fun = &ir.SelectorExpr{
			X:       c.FromOperand(cc.Value),
			Sel:     cc.Method.Name(),
			SelPos:  pos,
			SelType: cc.Method.Type(),
		}
	} else {
		fun = c.FromOperand(cc.Value)
	}

	return &ir.CallExpr{
		LeftParenPos: pos,
		Fun:          fun,
		Args:         c.FromOperandSlice(cc.Args),
		ResultType:   resultType,
		// Expanded bool
		// Follow *BlockRef
	}
}

func (c *converter) typeConversion(pos token.Pos, t types.Type, x ir.Expr) ir.Expr {
	// TODO: Determine if the IR needs a dedicated conversion expression.
	return &ir.CallExpr{
		LeftParenPos: pos,
		Fun:          &ir.TypeExpr{TypePos: pos, TypeRef: t},
		Args:         []ir.Expr{x},
		ResultType:   t,
	}
}

func (c *converter) FromFuncRef(fn *ssa.Function) ir.Expr {
	if def, ok := c.functionMap[fn]; ok {
		return def.Ref(fn.Pos())
	}

	panic(faults.New(`Unexpected function ref`).
		With(`package`, c.SsaPkg.Pkg.Path()).
		With(`operand`, fn.String()).
		With(`pos`, c.pos(fn.Pos())).
		With(`block`, c.curBlock.Index).
		With(`instr index`, c.curInstr).
		WithTypeOf(`type`, fn))
}

func (c *converter) FromFieldAddr(fa *ssa.FieldAddr) ir.Expr {
	x := c.FromOperand(fa.X)

	// TODO: Finish Implementing, probably using a selector or
	// a VarDef so that composure for fields can be determined.
	fmt.Println(`Type for FieldAddr: `, x.String())

	return nil
}

// TODO: Add conversion for ssa.Field here

func (c *converter) FromAlloc(a *ssa.Alloc) ir.Expr {
	// TODO: Determine if a.Heap needs to be tracked, and handle a.Comment
	//       allocations like (varargs) and (slicelit) better.
	elem := a.Type().Underlying().(*types.Pointer).Elem()
	return &ir.UnaryExpr{
		OpPos: a.Pos(),
		Op:    unaryOp.Reference,
		X: &ir.TypeLit{
			TypePos: a.Pos(),
			TypeRef: elem,
		},
		ResultType: a.Type(),
	}
}

func (c *converter) FromIndexAddr(ia *ssa.IndexAddr) ir.Expr {
	// TODO: X may be a pointer to an array that needs a dereference.
	return &ir.UnaryExpr{
		OpPos: ia.Pos(),
		Op:    unaryOp.Reference,
		X: &ir.IndexExpr{
			X:          c.FromOperand(ia.X),
			LeftPos:    ia.Pos(),
			Index:      c.FromOperand(ia.Index),
			ResultType: ia.Type().Underlying().(*types.Pointer).Elem(),
		},
		ResultType: ia.Type(),
	}
}

func (c *converter) FromIndex(i *ssa.Index) ir.Expr {
	return &ir.IndexExpr{
		X:          c.FromOperand(i.X),
		LeftPos:    i.Pos(),
		Index:      c.FromOperand(i.Index),
		ResultType: i.Type(),
	}
}

func (c *converter) FromLookup(l *ssa.Lookup) ir.Expr {
	// TODO: IR needs to handle l.CommaOk, the result type is a (value, ok) tuple.
	return &ir.IndexExpr{
		X:          c.FromOperand(l.X),
		LeftPos:    l.Pos(),
		Index:      c.FromOperand(l.Index),
		ResultType: l.Type(),
	}
}

func (c *converter) FromExtract(e *ssa.Extract) ir.Expr {
	// TODO: IR needs a way to represent reading a value out of a tuple.
	return &ir.IndexExpr{
		X:       c.FromOperand(e.Tuple),
		LeftPos: e.Pos(),
		Index: &ir.BasicLit{
			ValuePos:  e.Pos(),
			ValueType: types.Typ[types.Int],
			Value:     constant.MakeInt64(int64(e.Index)),
		},
		ResultType: e.Type(),
	}
}

func (c *converter) FromMakeMap(mm *ssa.MakeMap) ir.Expr {
	args := []ir.Expr{&ir.TypeExpr{TypePos: mm.Pos(), TypeRef: mm.Type()}}
	if mm.Reserve != nil {
		args = append(args, c.FromOperand(mm.Reserve))
	}
	return ir.NewBuiltinCall(`make`, mm.Pos(), mm.Type(), args...)
}

func (c *converter) FromMakeSlice(ms *ssa.MakeSlice) ir.Expr {
	return ir.NewBuiltinCall(`make`, ms.Pos(), ms.Type(),
		&ir.TypeExpr{TypePos: ms.Pos(), TypeRef: ms.Type()},
		c.FromOperand(ms.Len),
		c.FromOperand(ms.Cap))
}

func (c *converter) FromMakeChan(mc *ssa.MakeChan) ir.Expr {
	return ir.NewBuiltinCall(`make`, mc.Pos(), mc.Type(),
		&ir.TypeExpr{TypePos: mc.Pos(), TypeRef: mc.Type()},
		c.FromOperand(mc.Size))
}

// TODO: Add conversion for ssa.MakeClosure here

func (c *converter) FromMakeInterface(mi *ssa.MakeInterface) ir.Expr {
	return c.typeConversion(mi.Pos(), mi.Type(), c.FromOperand(mi.X))
}

func (c *converter) FromChangeType(ct *ssa.ChangeType) ir.Expr {
	return c.typeConversion(ct.Pos(), ct.Type(), c.FromOperand(ct.X))
}

func (c *converter) FromConvert(cv *ssa.Convert) ir.Expr {
	// TODO: Some conversions, e.g. string([]rune) or int to float, may need
	//       special handling by the target language.
	return c.typeConversion(cv.Pos(), cv.Type(), c.FromOperand(cv.X))
}

// TODO: Add conversion for ssa.ChangeInterface here
// TODO: Add conversion for ssa.MultiConvert here
// TODO: Add conversion for ssa.SliceToArrayPointer here

func (c *converter) FromSlice(s *ssa.Slice) ir.Expr {
	return &ir.SliceExpr{
		X:          c.FromOperand(s.X),
		LeftPos:    s.Pos(),
		Low:        c.fromOptOperand(s.Low),
		High:       c.fromOptOperand(s.High),
		Max:        c.fromOptOperand(s.Max),
		Slice3:     s.Max != nil,
		ResultType: s.Type(),
	}
}

func (c *converter) FromTypeAssert(ta *ssa.TypeAssert) ir.Expr {
	// TODO: IR needs to handle ta.CommaOk, the result type is a (value, ok) tuple.
	return &ir.TypeAssertExpr{
		X:          c.FromOperand(ta.X),
		LparenPos:  ta.Pos(),
		AssertType: &ir.TypeExpr{TypePos: ta.Pos(), TypeRef: ta.AssertedType},
		ResultType: ta.Type(),
	}
}

// TODO: Add conversion for ssa.FreeVar here
// TODO: Add conversion for ssa.Range here
// TODO: Add conversion for ssa.Next here

func (c *converter) FromOperand(v ssa.Value) ir.Expr {
	if c.embeddable(v) {
		return c.FromValue(v)
	}

	switch v := v.(type) {
	case *ssa.Const:
		return c.FromConst(v)
	case *ssa.Builtin:
		return c.FromBuiltin(v)
	}

	if varDef, ok := c.localVar[v]; ok {
		return varDef.Ref(v.Pos())
	}

	if globalDef, ok := c.globalMap[v]; ok {
		return globalDef.Ref(v.Pos())
	}

	if fnDef, ok := c.functionMap[v]; ok {
		return fnDef.Ref(v.Pos())
	}

	panic(faults.New(`Unexpected operand`).
		With(`package`, c.SsaPkg.Pkg.Path()).
		With(`operand`, v.String()).
		With(`pos`, c.pos(v.Pos())).
		With(`block`, c.curBlock.Index).
		With(`instr index`, c.curInstr).
		WithTypeOf(`type`, v))
}

func (c *converter) fromOptOperand(v ssa.Value) ir.Expr {
	if v == nil {
		return nil
	}
	return c.FromOperand(v)
}

func (c *converter) FromOperandSlice[T ssa.Value, S []T](vs S) []ir.Expr {
	es := make([]ir.Expr, len(vs))
	for i, v := range vs {
		es[i] = c.FromOperand(v)
	}
	return es
}

func (c *converter) embeddable(v ssa.Value) bool {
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
	if c.DisableEmbedding {
		return false
	}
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

func (c *converter) obstructionInstr(in ssa.Instruction) bool {
	switch x := in.(type) {
	// Add more as needed
	case *ssa.Call, *ssa.Send:
		return true
	case *ssa.UnOp:
		return x.Op == token.ARROW && !x.CommaOk
	}
	return false
}

// potentialSideeffect determines
func (c *converter) potentialSideeffect(in ssa.Instruction) bool {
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
