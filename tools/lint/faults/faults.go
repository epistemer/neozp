// Package faults reports a fault of the program's own that is answered as if
// somebody had been refused something, or as if nothing had been found:
//
//	if err := access.Allow(ctx, tx, id); err != nil {
//		return ErrCoolingOff
//	}
//
// Allow asks the database, and a database that is gone is no cooling-off. The
// caller reads a refusal, the cause is lost, and what would have been tried
// again isn't. The code reads right, since the refusal is what the call says
// most of the time.
//
// A finding is an if that compares with nil an error that a call returned, and
// nothing from there on looks at that error: it isn't returned, wrapped,
// logged, asked errors.Is or errors.As of, or given to any other function.
// What the code does on a fault tells three kinds apart:
//
//   - it names an error that the module declares: a refusal;
//   - it takes only the error's text and goes on;
//   - neither, so the call counts as one that found nothing. The other way
//     round, `if x, err := f(ctx); err == nil`, is this kind too.
//
// Only a call that takes a context.Context counts, one of a function literal
// that uses one, and a row's Scan: it asks something outside the program, which
// can fail by itself. A call without one works on what it was given, as strconv.Atoi, a
// currency's Parse and json.Unmarshal do. What it refuses is the caller's
// input, and a refusal is the right answer to that.
//
// Code that answers with another error, or ends the program, is no finding:
// whoever asked learns that it failed. Nor is one that asks the same function
// again where any yes is enough. Generated files and tests are skipped.
package faults

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"github.com/epistemer/neozp/tools/lint/internal/enums"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Analyzer is faults.
var Analyzer = &analysis.Analyzer{
	Name: "faults",
	Doc:  "report a fault that is answered as a refusal, or as nothing found",
	URL:  "https://github.com/epistemer/neozp/tree/main/tools/lint",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	prefix := enums.ModulePrefix(pass.Pkg.Path())
	for _, f := range pass.Files {
		if enums.Skip(pass.Fset, f) {
			continue
		}
		seen := read(pass, f)
		ast.Inspect(f, func(n ast.Node) bool {
			if s, ok := n.(*ast.IfStmt); ok {
				check(pass, prefix, s, seen)
			}
			return true
		})
	}
	return nil, nil
}

func check(pass *analysis.Pass, prefix string, s *ast.IfStmt, seen *errs) {
	for _, op := range []token.Token{token.NEQ, token.EQL} {
		for _, c := range compared(pass, s.Cond, op) {
			obj, calls := types.Object(nil), []*ast.CallExpr{c.call}
			if c.id != nil {
				obj = pass.TypesInfo.Uses[c.id]
				calls = seen.madeBy(obj, c.id.Pos())
			}
			// The nearest call whose fault nothing looks at. One finding is enough.
			for _, call := range calls {
				if call != nil && seen.canFail(call) && report(pass, prefix, s, seen, op, c, obj, call) {
					break
				}
			}
		}
	}
}

// report reports whether s drops the fault of call that obj holds, and says so.
func report(pass *analysis.Pass, prefix string, s *ast.IfStmt, seen *errs, op token.Token, c comparison, obj types.Object, call *ast.CallExpr) bool {
	// answer is what runs on a fault, nil when s has nothing for it. other is the
	// branch that a fault gets to as well, when something else is asked too.
	answer, other := ast.Stmt(s.Body), s.Else
	if op == token.EQL {
		answer, other = other, answer
	}
	if c.sure {
		other = nil
	}
	gone := c.sure && answer != nil && leaves(answer) && !jumps(answer)
	if seen.mentions(obj, call, s.Cond) || seen.lookedAt(obj, s, other, call, gone) || op == token.EQL && seen.asksAgain(s, call) {
		return false
	}
	kind, told := "counts as nothing found", "return the error, or say what it was"
	if answer != nil {
		looked, text := seen.uses(obj, call, answer)
		if looked || text && leaves(answer) || seen.failsAnother(answer) {
			return false
		}
		if text {
			kind = "is kept as text"
		} else if r := refusal(pass, prefix, answer); r != "" {
			kind, told = "is answered with "+r, "ask errors.Is for the refusal it means, and return any other error"
		}
	}
	what := "a fault of " + name(pass, call) + " " + kind
	pass.Report(analysis.Diagnostic{Pos: s.Pos(), URL: pass.Analyzer.URL, Category: what, Message: what + "; " + told})
	return true
}

// name is the function that call calls, as it is written, or as its type and its
// name where other calls or texts stand before it.
func name(pass *analysis.Pass, call *ast.CallExpr) string {
	plain := true
	ast.Inspect(call.Fun, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.CallExpr, *ast.BasicLit, *ast.CompositeLit, *ast.FuncLit:
			plain = false
		}
		return plain
	})
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if plain || !ok {
		return types.ExprString(call.Fun)
	}
	if recv := fn.Signature().Recv(); recv != nil {
		return types.TypeString(recv.Type(), func(*types.Package) string { return "" }) + "." + fn.Name()
	}
	return fn.Name()
}

// comparison is an error that a condition compares with nil: a variable, or a
// call whose error has no name.
type comparison struct {
	id   *ast.Ident
	call *ast.CallExpr
	sure bool // a fault always gets to the branch for one, whatever else is asked
}

// compared are the errors that cond compares with nil by op, alone or beside
// other conditions. Behind a !, == counts as != and && as ||. What a boolean is
// compared with, or a function makes of it, says nothing of the fault.
func compared(pass *analysis.Pass, cond ast.Expr, op token.Token) (found []comparison) {
	// With ||, one != nil is enough for the if. With &&, one != nil is for the else.
	through := token.LOR
	if op == token.EQL {
		through = token.LAND
	}
	opposite := map[token.Token]token.Token{token.LAND: token.LOR, token.LOR: token.LAND, token.EQL: token.NEQ, token.NEQ: token.EQL}
	var in func(e ast.Expr, sure, turned bool)
	in = func(e ast.Expr, sure, turned bool) {
		switch e := ast.Unparen(e).(type) {
		case *ast.UnaryExpr:
			if e.Op == token.NOT {
				in(e.X, sure, !turned)
			}
		case *ast.BinaryExpr:
			is := e.Op
			if turned {
				is = opposite[is]
			}
			switch is {
			case token.LAND, token.LOR:
				in(e.X, sure && is == through, turned)
				in(e.Y, sure && is == through, turned)
			case op:
				x, y := ast.Unparen(e.X), ast.Unparen(e.Y)
				if pass.TypesInfo.Types[x].IsNil() {
					x, y = y, x
				}
				if !pass.TypesInfo.Types[y].IsNil() || !isError(pass.TypesInfo.TypeOf(x)) {
					return
				}
				switch x := x.(type) {
				case *ast.Ident:
					found = append(found, comparison{id: x, sure: sure})
				case *ast.CallExpr:
					found = append(found, comparison{call: x, sure: sure})
				}
			}
		}
	}
	in(cond, true, false)
	return found
}

var errorType = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

func isError(t types.Type) bool { return t != nil && types.Implements(t, errorType) }

// errs are a file's error variables: what made each one, and where it is
// read.
type errs struct {
	pass  *analysis.Pass
	made  map[types.Object][]assignment
	empty map[types.Object]bool // those that begin as nil: declared without a value, or a result with a name
	reads map[types.Object][]token.Pos
	nils  map[token.Pos]bool            // the reads that only compare with nil
	conds map[token.Pos]bool            // those of them that a condition asks
	funcs map[types.Object]*ast.FuncLit // the function literals that variables hold
	bare  []bare                        // the returns that name nothing
	next  map[ast.Stmt][]ast.Stmt       // what follows an if in its block
}

type bare struct {
	at token.Pos
	of *ast.FuncType // of the function that it ends
}

type assignment struct {
	at    token.Pos     // its end
	value ast.Expr      // what it gives, or the call that gives it with others
	call  *ast.CallExpr // nil for a value that no call made
	block ast.Node      // the block that it stands in
}

func (a assignment) sameBlock(pos token.Pos) bool {
	return a.block.Pos() <= pos && pos < a.block.End()
}

func read(pass *analysis.Pass, f *ast.File) *errs {
	e := &errs{pass: pass, made: map[types.Object][]assignment{}, empty: map[types.Object]bool{}, reads: map[types.Object][]token.Pos{}, nils: map[token.Pos]bool{}, conds: map[token.Pos]bool{}, funcs: map[types.Object]*ast.FuncLit{}, next: map[ast.Stmt][]ast.Stmt{}}
	written := map[*ast.Ident]bool{}
	var stack []ast.Node
	block := ast.Node(f)
	assign := func(at token.Pos, lhs, rhs []ast.Expr) {
		for i, l := range lhs {
			id, ok := l.(*ast.Ident)
			if !ok {
				continue
			}
			written[id] = true
			r := rhs[0]
			if len(rhs) == len(lhs) {
				r = rhs[i]
			}
			obj := pass.TypesInfo.ObjectOf(id)
			if fn, ok := ast.Unparen(r).(*ast.FuncLit); ok {
				e.funcs[obj] = fn
			}
			if obj != nil && isError(obj.Type()) {
				call, _ := ast.Unparen(r).(*ast.CallExpr)
				if i < len(lhs)-1 && len(rhs) == 1 {
					call = nil // an answer of the call's, before its own error
				}
				e.made[obj] = append(e.made[obj], assignment{at, r, call, block})
			}
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, n)
		}
		for i, in := range slices.Backward(stack) {
			switch in := in.(type) {
			case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause, *ast.File:
				block = in
			case *ast.IfStmt: // what an else if begins with runs only when the if's body doesn't
				if before, ok := stack[max(i-1, 0)].(*ast.IfStmt); !ok || before.Else != ast.Stmt(in) {
					continue
				}
				block = in
			default:
				continue
			}
			break
		}
		switch n := n.(type) {
		case *ast.BlockStmt:
			for i, s := range n.List {
				if s, ok := s.(*ast.IfStmt); ok {
					e.next[s] = n.List[i+1:]
				}
			}
		case *ast.AssignStmt:
			assign(n.End(), n.Lhs, n.Rhs)
		case *ast.ValueSpec:
			if len(n.Values) > 0 {
				lhs := make([]ast.Expr, len(n.Names))
				for i, id := range n.Names {
					lhs[i] = id
				}
				assign(n.End(), lhs, n.Values)
				break
			}
			for _, id := range n.Names {
				e.empty[pass.TypesInfo.Defs[id]] = true
			}
		case *ast.FuncType:
			if n.Results == nil {
				break
			}
			for _, r := range n.Results.List {
				for _, id := range r.Names {
					e.empty[pass.TypesInfo.Defs[id]] = true
				}
			}
		case *ast.BinaryExpr:
			if x, y := ast.Unparen(n.X), ast.Unparen(n.Y); pass.TypesInfo.Types[x].IsNil() || pass.TypesInfo.Types[y].IsNil() {
				e.nils[x.Pos()], e.nils[y.Pos()] = true, true
				if asked(stack) {
					e.conds[x.Pos()], e.conds[y.Pos()] = true, true
				}
			}
		case *ast.ReturnStmt:
			if len(n.Results) == 0 {
				e.bare = append(e.bare, bare{n.Pos(), funcType(stack)})
			}
		case *ast.Ident:
			if obj := pass.TypesInfo.Uses[n]; obj != nil && !written[n] && isError(obj.Type()) {
				e.reads[obj] = append(e.reads[obj], n.Pos())
			}
		}
		return true
	})
	return e
}

// asked reports whether the last node of stack stands in the condition of an if.
func asked(stack []ast.Node) bool {
	at := stack[len(stack)-1]
	for _, in := range slices.Backward(stack) {
		switch in := in.(type) {
		case *ast.IfStmt:
			return in.Cond.Pos() <= at.Pos() && at.Pos() < in.Cond.End()
		case ast.Stmt, *ast.FuncLit:
			return false
		}
	}
	return false
}

// funcType is the type of the function that the last node of stack stands in.
func funcType(stack []ast.Node) *ast.FuncType {
	for _, in := range slices.Backward(stack) {
		switch in := in.(type) {
		case *ast.FuncLit:
			return in.Type
		case *ast.FuncDecl:
			return in.Type
		}
	}
	return nil
}

// madeBy are the calls whose errors obj may hold at pos, the nearest first, as
// the code is written. An assignment in a block that pos is not in, such as an
// if before it, leaves room for the one before.
func (e *errs) madeBy(obj types.Object, pos token.Pos) (calls []*ast.CallExpr) {
	for _, a := range slices.Backward(e.made[obj]) {
		if a.at > pos {
			continue
		}
		calls = append(calls, a.call)
		if a.sameBlock(pos) {
			break
		}
	}
	return calls
}

// lookedAt reports whether the code around s does something with the error
// that call made: it reads it, or a return that names nothing hands it on. A
// comparison with nil after s is no look. One that an if before it asks is where
// the error was dealt with, or the finding. Of s itself only other counts, the
// branch that a fault may get to beside its own, nil when there is none. With
// gone, a fault doesn't get past s.
func (e *errs) lookedAt(obj types.Object, s *ast.IfStmt, other ast.Stmt, call *ast.CallExpr, gone bool) bool {
	return slices.ContainsFunc(e.readsOf(obj), func(at token.Pos) bool {
		switch {
		case at < s.Pos():
			if e.nils[at] && !e.conds[at] {
				return false
			}
		case other != nil && other.Pos() <= at && at < other.End():
			if e.nils[at] {
				return false
			}
		case at < s.End() || gone || e.nils[at]:
			return false
		}
		return slices.Contains(e.madeBy(obj, at), call)
	})
}

// readsOf is where obj is read: by its name, or by a return that names nothing
// in the function whose result it is.
func (e *errs) readsOf(obj types.Object) []token.Pos {
	reads := e.reads[obj]
	if v, ok := obj.(*types.Var); ok && v.Kind() == types.ResultVar {
		reads = slices.Clone(reads)
		for _, r := range e.bare {
			if r.of != nil && r.of.Pos() <= obj.Pos() && obj.Pos() < r.of.End() {
				reads = append(reads, r.at)
			}
		}
	}
	return reads
}

// asksAgain reports whether what follows s calls the function that call does:
// one of several is enough, and the last one's error is the answer.
//
//	if err := may(ctx, View); err == nil {
//		return nil
//	}
//	return may(ctx, Make)
func (e *errs) asksAgain(s *ast.IfStmt, call *ast.CallExpr) bool {
	fn := typeutil.Callee(e.pass.TypesInfo, call)
	if fn == nil || !leaves(s.Body) {
		return false
	}
	found := false
	for _, after := range e.next[s] {
		ast.Inspect(after, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok && typeutil.Callee(e.pass.TypesInfo, c) == fn {
				found = true
			}
			return !found
		})
	}
	return found
}

// canFail reports whether call can fail by itself: it takes a context, or it
// calls a function literal that uses one.
func (e *errs) canFail(call *ast.CallExpr) bool {
	if fn, ok := typeutil.Callee(e.pass.TypesInfo, call).(*types.Func); ok && fn.FullName() == "net/http.NewRequestWithContext" {
		return false // it asks nobody: only an address that can't be one fails it
	}
	if e.scans(call) {
		return true
	}
	for _, a := range call.Args {
		if isContext(e.pass.TypesInfo.TypeOf(a)) {
			return true
		}
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	fn, ok := e.funcs[e.pass.TypesInfo.Uses[id]]
	if !ok {
		return false
	}
	found := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && isContext(e.pass.TypesInfo.TypeOf(id)) {
			found = true
		}
		return !found
	})
	return found
}

// scans reports whether call is a row's Scan(...any) error, as those of
// database/sql and pgx, which wait for the database.
func (e *errs) scans(call *ast.CallExpr) bool {
	fn, ok := typeutil.Callee(e.pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Name() != "Scan" {
		return false
	}
	sig := fn.Signature()
	return sig.Recv() != nil && sig.Variadic() && sig.Params().Len() == 1 && sig.Results().Len() == 1 && isError(sig.Results().At(0).Type())
}

func isContext(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Obj().Name() == "Context" && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "context"
}

// mentions reports whether cond gives the error of call that obj holds to a
// function, as errors.Is.
func (e *errs) mentions(obj types.Object, call *ast.CallExpr, cond ast.Expr) bool {
	found := false
	ast.Inspect(cond, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			looked, text := e.uses(obj, call, c)
			found = found || looked || text
		}
		return !found
	})
	return found
}

// uses reports whether n does anything with the error of call that obj holds,
// and whether it takes its text. To give obj another value is not to look at it.
func (e *errs) uses(obj types.Object, call *ast.CallExpr, n ast.Node) (looked, text bool) {
	holds := func(at ast.Node) bool {
		return obj != nil && slices.Contains(e.readsOf(obj), at.Pos()) && slices.Contains(e.madeBy(obj, at.Pos()), call)
	}
	ast.Inspect(n, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok && len(c.Args) == 0 {
			if s, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr); ok && s.Sel.Name == "Error" {
				if id, ok := ast.Unparen(s.X).(*ast.Ident); ok && holds(id) {
					text = true
					return false
				}
			}
		}
		switch n := n.(type) {
		case *ast.Ident:
			looked = looked || holds(n)
		case *ast.ReturnStmt:
			looked = looked || len(n.Results) == 0 && holds(n)
		}
		return true
	})
	return looked, text
}

// leaves reports whether s ends its function: its text went where a return
// takes it, as a page's message.
func leaves(s ast.Stmt) bool {
	b, ok := s.(*ast.BlockStmt)
	if !ok || len(b.List) == 0 {
		return false
	}
	_, ok = b.List[len(b.List)-1].(*ast.ReturnStmt)
	return ok
}

// jumps reports whether s may go on after itself by a break, a continue or a
// goto, one of a loop inside it too.
func jumps(s ast.Stmt) bool {
	found := false
	ast.Inspect(s, func(n ast.Node) bool {
		if _, ok := n.(*ast.BranchStmt); ok {
			found = true
		}
		return !found
	})
	return found
}

// failsAnother reports whether s returns an error that a variable of its
// function holds, or ends the program.
func (e *errs) failsAnother(s ast.Stmt) bool {
	pass := e.pass
	found := false
	ast.Inspect(s, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			if len(n.Results) == 0 {
				found = e.handsOn(n)
			}
			for _, r := range n.Results {
				if id, ok := ast.Unparen(r).(*ast.Ident); ok {
					if v, ok := pass.TypesInfo.Uses[id].(*types.Var); ok && isError(v.Type()) && !declared(v) && !e.settled(v, id.Pos()) {
						found = true
					}
				}
			}
		case *ast.CallExpr:
			switch fn := typeutil.Callee(pass.TypesInfo, n).(type) {
			case *types.Builtin:
				found = found || fn.Name() == "panic"
			case *types.Func:
				found = found || fn.FullName() == "os.Exit"
			}
		}
		return !found
	})
	return found
}

// handsOn reports whether a return that names nothing gives an error that the
// function was given or made: one of its named results holds it.
func (e *errs) handsOn(n *ast.ReturnStmt) bool {
	for v, made := range e.made {
		first := func(a assignment) bool { return a.at <= n.Pos() }
		if v, ok := v.(*types.Var); ok && slices.Contains(e.readsOf(v), n.Pos()) && slices.ContainsFunc(made, first) && !e.settled(v, n.Pos()) {
			return true
		}
	}
	return false
}

// settled reports whether v holds at pos what the code gave it there: nil, or an
// error that a package declares. An assignment in a block that pos is not in
// leaves room for the one before, as in madeBy, and for what a parameter or the
// variable of a loop holds from the start.
func (e *errs) settled(v *types.Var, pos token.Pos) bool {
	given := false
	for _, a := range slices.Backward(e.made[v]) {
		if a.at > pos {
			continue
		}
		if !e.isGiven(a.value) {
			return false
		}
		if a.sameBlock(pos) {
			return true
		}
		given = true
	}
	return given && e.empty[v]
}

// isGiven reports whether value is nil or an error that a package declares.
func (e *errs) isGiven(value ast.Expr) bool {
	if e.pass.TypesInfo.Types[value].IsNil() {
		return true
	}
	id, ok := ast.Unparen(value).(*ast.Ident)
	if sel, is := ast.Unparen(value).(*ast.SelectorExpr); is {
		id, ok = sel.Sel, true
	}
	if !ok {
		return false
	}
	from, ok := e.pass.TypesInfo.Uses[id].(*types.Var)
	return ok && declared(from)
}

func declared(v *types.Var) bool { return v.Pkg() != nil && v.Parent() == v.Pkg().Scope() }

// refusal is the error that the module declares and s names, "" if there is
// none.
func refusal(pass *analysis.Pass, prefix string, s ast.Stmt) string {
	name := ""
	ast.Inspect(s, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok || name != "" {
			return true
		}
		if v, ok := pass.TypesInfo.Uses[id].(*types.Var); ok && declared(v) && isError(v.Type()) && enums.InModule(v.Pkg().Path(), prefix) {
			name = v.Name()
			if v.Pkg() != pass.Pkg {
				name = v.Pkg().Name() + "." + name
			}
		}
		return true
	})
	return name
}
