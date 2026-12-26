// Package idparams reports string literals passed to a parameter whose
// name says it holds an identifier, such as record(ctx, tx, by,
// "deposit.seal", ...) where the parameter is `action string`. An
// identifier written at the call is not declared anywhere, so nothing
// lists the values, a page cannot label them, and a typo is a new value.
// Declare it, and give the parameter a declared type.
//
// The names are action, kind, purpose, scope, perm, permission, state,
// status, typ, mode, role, event, op and operation; -idparams.names
// replaces the list. Only functions of the checked package's own module
// count. Generated files are skipped.
package idparams

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"github.com/epistemer/neozp/tools/lint/internal/enums"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Analyzer is idparams.
var Analyzer = &analysis.Analyzer{
	Name: "idparams",
	Doc:  "report string literals passed to identifier parameters",
	URL:  "https://github.com/epistemer/neozp/tree/main/tools/lint",
	Run:  run,
}

var names = "action,kind,purpose,scope,perm,permission,state,status,typ,mode,role,event,op,operation"

func init() {
	Analyzer.Flags.StringVar(&names, "names", names, "comma-separated parameter names that hold identifiers")
}

func run(pass *analysis.Pass) (any, error) {
	want := map[string]bool{}
	for _, n := range strings.Split(names, ",") {
		if n = strings.TrimSpace(n); n != "" {
			want[n] = true
		}
	}
	prefix := enums.ModulePrefix(pass.Pkg.Path())
	for _, f := range pass.Files {
		if enums.Skip(pass.Fset, f) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
			if !ok || fn.Pkg() == nil || !enums.InModule(fn.Pkg().Path(), prefix) {
				return true
			}
			sig := fn.Type().(*types.Signature)
			for i, arg := range call.Args {
				p := param(sig, i)
				if p == nil || !want[p.Name()] {
					continue
				}
				b, ok := types.Unalias(p.Type()).(*types.Basic)
				if !ok || b.Kind() != types.String {
					continue
				}
				lit, ok := ast.Unparen(arg).(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING || lit.Value == `""` {
					continue
				}
				pass.Reportf(lit.Pos(), "%s passed as %s to %s; declare it and give %s a declared type", lit.Value, p.Name(), fn.Name(), p.Name())
			}
			return true
		})
	}
	return nil, nil
}

func param(sig *types.Signature, i int) *types.Var {
	ps := sig.Params()
	if ps.Len() == 0 {
		return nil
	}
	if sig.Variadic() && i >= ps.Len()-1 {
		return nil
	}
	if i >= ps.Len() {
		return nil
	}
	return ps.At(i)
}
