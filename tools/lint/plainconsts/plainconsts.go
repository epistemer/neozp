// Package plainconsts reports a string constant with no declared type that
// stands for a value:
//
//	const TopAssets = "assets" // want a declared type
//	type Spec struct{ Top string }
//
// The constant has a name, so it looks declared, but its type is string: the
// field or parameter that takes it takes any other text too, and a misspelt
// value compiles. enumlit cannot see it, because an enumeration is a defined
// type with constants.
//
// It reports a constant whose type is string, typed so or untyped, whose
// text is one word ("assets", "owed_to_lenders", "ledger.roll_up"), and which
// its own package sets as a struct field, passes to one of the module's own
// functions, compares, switches on, returns, assigns, lists or uses as a map
// key, or does not use at all, being there for others. A constant switched on
// is reported whatever its text ("1901").
//
// Text that is no value is left alone: a constant that is only joined to
// other text (a prefix, a piece of SQL), or only given to a package outside
// the module, such as a header or cookie name, whose API takes a string.
// Generated files, and test helper packages (a name ending in "test"), are
// skipped.
package plainconsts

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"regexp"

	"github.com/epistemer/neozp/tools/lint/internal/enums"
	"golang.org/x/tools/go/analysis"
)

// Analyzer is plainconsts.
var Analyzer = &analysis.Analyzer{
	Name: "plainconsts",
	Doc:  "report string constants that stand for a value and have no declared type",
	URL:  "https://github.com/epistemer/neozp/tree/main/tools/lint",
	Run:  run,
}

var word = regexp.MustCompile(`^[a-z][a-z0-9]*([_.:-][a-z0-9]+)*$`)

// use is what a package does with a constant.
type use int

const (
	none     use = iota
	neutral      // joined to other text, or given to another module's package
	value        // kept, passed on or compared as a value
	switched     // a case of a switch
)

func run(pass *analysis.Pass) (any, error) {
	if enums.IsTestHelper(pass.Pkg) {
		return nil, nil
	}
	prefix := enums.ModulePrefix(pass.Pkg.Path())
	seen := map[types.Object]use{}
	var order []*ast.Ident
	for _, f := range pass.Files {
		if ast.IsGenerated(f) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			vs, ok := n.(*ast.ValueSpec)
			if !ok {
				return true
			}
			for _, id := range vs.Names {
				c, ok := pass.TypesInfo.Defs[id].(*types.Const)
				if !ok || c.Name() == "_" || c.Val().Kind() != constant.String || constant.StringVal(c.Val()) == "" {
					continue
				}
				if _, basic := types.Unalias(c.Type()).(*types.Basic); basic {
					seen[c] = none
					order = append(order, id)
				}
			}
			return true
		})
	}
	if len(order) == 0 {
		return nil, nil
	}
	for _, f := range pass.Files {
		var stack []ast.Node
		ast.Inspect(f, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			if id, ok := n.(*ast.Ident); ok {
				if c := pass.TypesInfo.Uses[id]; c != nil {
					if was, ok := seen[c]; ok {
						seen[c] = max(was, useOf(pass, prefix, id, stack))
					}
				}
			}
			stack = append(stack, n)
			return true
		})
	}
	for _, id := range order {
		c := pass.TypesInfo.Defs[id].(*types.Const)
		text := constant.StringVal(c.Val())
		switch u := seen[c]; {
		case u == switched, u == value && word.MatchString(text), u == none && word.MatchString(text):
			key := fmt.Sprintf("%s has no declared type", id.Name)
			pass.Report(analysis.Diagnostic{Pos: id.Pos(), URL: pass.Analyzer.URL, Category: key,
				Message: fmt.Sprintf("%s (%q) has no declared type, so any text passes for it; give it one, and the field or parameter that takes it", id.Name, text)})
		}
	}
	return nil, nil
}

func useOf(pass *analysis.Pass, prefix string, id *ast.Ident, stack []ast.Node) use {
	var e ast.Expr = id
	i := len(stack) - 1
	for ; i >= 0; i-- {
		p, ok := stack[i].(*ast.ParenExpr)
		if !ok {
			break
		}
		e = p
	}
	if i < 0 {
		return neutral
	}
	switch p := stack[i].(type) {
	case *ast.BinaryExpr:
		if p.Op == token.ADD {
			return neutral
		}
		return value
	case *ast.CaseClause:
		return switched
	case *ast.CallExpr:
		return argument(pass, prefix, p, e)
	case *ast.KeyValueExpr:
		return held(pass, prefix, stack[:i])
	case *ast.CompositeLit:
		return held(pass, prefix, stack[:i+1])
	case *ast.IndexExpr:
		return holder(pass, prefix, pass.TypesInfo.TypeOf(p.X))
	}
	return value
}

func argument(pass *analysis.Pass, prefix string, call *ast.CallExpr, e ast.Expr) use {
	fun := pass.TypesInfo.Types[call.Fun]
	if fun.IsType() {
		// Converted to a declared type by hand each time it is used.
		return value
	}
	if fun.Type == nil {
		return neutral
	}
	sig, ok := fun.Type.Underlying().(*types.Signature)
	if !ok || fun.IsBuiltin() {
		return value
	}
	for k, a := range call.Args {
		if a != e || sig.Params().Len() == 0 {
			continue
		}
		v := sig.Params().At(min(k, sig.Params().Len()-1))
		if v.Pkg() == nil || !enums.InModule(v.Pkg().Path(), prefix) {
			return neutral
		}
	}
	return value
}

// held is the use of a constant inside the innermost composite literal of
// stack: a field, an element or a key.
func held(pass *analysis.Pass, prefix string, stack []ast.Node) use {
	for i := len(stack) - 1; i >= 0; i-- {
		if cl, ok := stack[i].(*ast.CompositeLit); ok {
			return holder(pass, prefix, pass.TypesInfo.TypeOf(cl))
		}
	}
	return value
}

// holder is neutral for a type another module declares, whose fields and keys
// are strings because that module says so.
func holder(pass *analysis.Pass, prefix string, t types.Type) use {
	if t == nil {
		return value
	}
	t = types.Unalias(t)
	if p, ok := t.(*types.Pointer); ok {
		t = types.Unalias(p.Elem())
	}
	if n, ok := t.(*types.Named); ok && (n.Obj().Pkg() == nil || !enums.InModule(n.Obj().Pkg().Path(), prefix)) {
		return neutral
	}
	return value
}
