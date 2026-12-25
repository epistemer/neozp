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
// Only a call that takes a context.Context counts, and one of a function
// literal that uses one: it asks something outside the program, which can fail
// by itself. A call without one works on what it was given, as strconv.Atoi, a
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
		for _, id := range compared(pass, s.Cond, op) {
			obj := pass.TypesInfo.Uses[id]
			calls := seen.madeBy(obj, id.Pos())
			if len(calls) == 0 || calls[0] == nil {
				continue
			}
			call := calls[0]
			if !seen.canFail(call) || inCall(pass, obj, s.Cond) || seen.lookedAt(obj, s, call) || op == token.EQL && seen.asksAgain(s, call) {
				continue
			}
			// answer is what runs on a fault, nil when s has nothing for it.
			answer := ast.Stmt(s.Body)
			if op == token.EQL {
				answer = s.Else
			}
			kind, told := "counts as nothing found", "return the error, or say what it was"
			if answer != nil {
				looked, text := uses(pass, obj, answer)
				if looked || text && leaves(answer) || failsAnother(pass, answer) {
					continue
				}
				if text {
					kind = "is kept as text"
				} else if r := refusal(pass, prefix, answer); r != "" {
					kind, told = "is answered with "+r, "ask errors.Is for the refusal it means, and return any other error"
				}
			}
			what := "a fault of " + types.ExprString(call.Fun) + " " + kind
			pass.Report(analysis.Diagnostic{Pos: s.Pos(), URL: pass.Analyzer.URL, Category: what, Message: what + "; " + told})
		}
	}
}

// compared are the errors that cond compares with nil by op, alone or beside
// other conditions.
func compared(pass *analysis.Pass, cond ast.Expr, op token.Token) (ids []*ast.Ident) {
	ast.Inspect(cond, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		b, ok := n.(*ast.BinaryExpr)
		if !ok || b.Op != op {
			return true
		}
		x, y := ast.Unparen(b.X), ast.Unparen(b.Y)
		if pass.TypesInfo.Types[x].IsNil() {
			x, y = y, x
		}
		if id, ok := x.(*ast.Ident); ok && pass.TypesInfo.Types[y].IsNil() && isError(pass.TypesInfo.TypeOf(id)) {
			ids = append(ids, id)
		}
		return true
	})
	return ids
}

var errorType = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

func isError(t types.Type) bool { return t != nil && types.Implements(t, errorType) }

// errs are a file's error variables: what made each one, and where it is
// read.
type errs struct {
	pass  *analysis.Pass
	made  map[types.Object][]assignment
	reads map[types.Object][]token.Pos
	nils  map[token.Pos]bool            // the reads that only compare with nil
	funcs map[types.Object]*ast.FuncLit // the function literals that variables hold
	bare  []token.Pos                   // the returns that name nothing
	next  map[ast.Stmt][]ast.Stmt       // what follows an if in its block
}

type assignment struct {
	at    token.Pos     // its end
	call  *ast.CallExpr // nil for a value that no call made
	block ast.Node      // the block that it stands in
}

func (a assignment) sameBlock(pos token.Pos) bool {
	return a.block.Pos() <= pos && pos < a.block.End()
}

func read(pass *analysis.Pass, f *ast.File) *errs {
	e := &errs{pass: pass, made: map[types.Object][]assignment{}, reads: map[types.Object][]token.Pos{}, nils: map[token.Pos]bool{}, funcs: map[types.Object]*ast.FuncLit{}, next: map[ast.Stmt][]ast.Stmt{}}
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
				e.made[obj] = append(e.made[obj], assignment{at, call, block})
			}
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, n)
		}
		for _, in := range slices.Backward(stack) {
			switch in.(type) {
			case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause, *ast.File:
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
			}
		case *ast.BinaryExpr:
			if x, y := ast.Unparen(n.X), ast.Unparen(n.Y); pass.TypesInfo.Types[x].IsNil() || pass.TypesInfo.Types[y].IsNil() {
				e.nils[x.Pos()], e.nils[y.Pos()] = true, true
			}
		case *ast.ReturnStmt:
			if len(n.Results) == 0 {
				e.bare = append(e.bare, n.Pos())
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
// comparison with nil after s is no look, and one before s is where the error
// was dealt with, or the finding.
func (e *errs) lookedAt(obj types.Object, s *ast.IfStmt, call *ast.CallExpr) bool {
	reads := e.reads[obj]
	if v, ok := obj.(*types.Var); ok && v.Kind() == types.ResultVar {
		for _, at := range e.bare {
			if at >= s.End() && obj.Parent().Contains(at) {
				reads = append(reads[:len(reads):len(reads)], at)
			}
		}
	}
	return slices.ContainsFunc(reads, func(at token.Pos) bool {
		inside := s.Pos() <= at && at < s.End()
		return !inside && (at < s.Pos() || !e.nils[at]) && slices.Contains(e.madeBy(obj, at), call)
	})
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

func isContext(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Obj().Name() == "Context" && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "context"
}

// inCall reports whether cond gives the error to a function, as errors.Is.
func inCall(pass *analysis.Pass, obj types.Object, cond ast.Expr) bool {
	found := false
	ast.Inspect(cond, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok && mentions(pass, obj, c) {
			found = true
		}
		return !found
	})
	return found
}

func mentions(pass *analysis.Pass, obj types.Object, n ast.Node) bool {
	looked, text := uses(pass, obj, n)
	return looked || text
}

// uses reports whether n does anything with the error itself, and whether it
// takes its text.
func uses(pass *analysis.Pass, obj types.Object, n ast.Node) (looked, text bool) {
	ast.Inspect(n, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok && len(c.Args) == 0 {
			if s, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr); ok && s.Sel.Name == "Error" {
				if id, ok := ast.Unparen(s.X).(*ast.Ident); ok && pass.TypesInfo.Uses[id] == obj {
					text = true
					return false
				}
			}
		}
		if id, ok := n.(*ast.Ident); ok && pass.TypesInfo.Uses[id] == obj {
			looked = true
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

// failsAnother reports whether s returns an error that a variable of its
// function holds, or ends the program.
func failsAnother(pass *analysis.Pass, s ast.Stmt) bool {
	found := false
	ast.Inspect(s, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			for _, r := range n.Results {
				if id, ok := ast.Unparen(r).(*ast.Ident); ok {
					if v, ok := pass.TypesInfo.Uses[id].(*types.Var); ok && isError(v.Type()) && !declared(v) {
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
