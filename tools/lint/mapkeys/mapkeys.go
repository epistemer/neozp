// Package mapkeys reports string literals used as map keys: in a map
// composite literal or an index expression on a map whose key type is
// string. A key written by hand at both ends, by the code that fills a
// payload and the code that reads it, is a contract the compiler does not
// see; a typo in either drops the value without a word. Carry the data in a
// struct, or give the keys a type with declared constants.
//
// Many hand-written keys are harmless, so mapkeys is meant to run with a
// baseline (see the neozp-lint command): the keys already there are
// listed, and a new one fails the build until it is declared or added to
// the baseline in review. Keys of a defined string type are left to
// enumlit. Generated files are skipped.
package mapkeys

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"github.com/epistemer/neozp/tools/lint/internal/enums"
	"golang.org/x/tools/go/analysis"
)

// Analyzer is mapkeys.
var Analyzer = &analysis.Analyzer{
	Name: "mapkeys",
	Doc:  "report string literals used as map keys",
	URL:  "https://github.com/epistemer/neozp/tree/main/tools/lint",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range pass.Files {
		if enums.Skip(pass.Fset, f) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch e := n.(type) {
			case *ast.CompositeLit:
				if !plainStringKeys(pass.TypesInfo.TypeOf(e)) {
					return true
				}
				for _, elt := range e.Elts {
					if kv, ok := elt.(*ast.KeyValueExpr); ok {
						report(pass, kv.Key)
					}
				}
			case *ast.IndexExpr:
				if plainStringKeys(pass.TypesInfo.TypeOf(e.X)) {
					report(pass, e.Index)
				}
			}
			return true
		})
	}
	return nil, nil
}

func report(pass *analysis.Pass, key ast.Expr) {
	lit, ok := ast.Unparen(key).(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING || lit.Value == `""` {
		return
	}
	pass.Report(analysis.Diagnostic{Pos: lit.Pos(), URL: pass.Analyzer.URL,
		// The baseline's key, unchanged since the check's first message. That
		// message asked for a constant, and got constants with no type.
		Category: fmt.Sprintf("map key %s is written by hand; declare it as a constant or use a struct", lit.Value),
		Message:  fmt.Sprintf("map key %s is written by hand; use a struct, or a key type with declared constants", lit.Value)})
}

// plainStringKeys reports whether t is a map whose key type is string
// itself, not a defined type.
func plainStringKeys(t types.Type) bool {
	if t == nil {
		return false
	}
	m, ok := t.Underlying().(*types.Map)
	if !ok {
		return false
	}
	b, ok := types.Unalias(m.Key()).(*types.Basic)
	return ok && b.Kind() == types.String
}
