// Package strfields reports a plain-string struct field compared to a
// string literal. A field that the code compares to fixed words is an
// enumeration nobody declared: nothing lists its values, a page cannot
// label them, and a misspelt word compiles. enumlit catches a literal equal
// to a declared value; strfields catches the values no one declared yet,
// such as `in.Kind == "provider_refund"` where Kind is a string.
//
// It reports a literal compared (== or !=) to, or a case of a switch on, a
// field whose type has string as its underlying type and no constants, of
// a struct declared in the checked package's own module. The empty string
// is never reported. Generated files are skipped.
package strfields

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"

	"github.com/epistemer/neozp/tools/lint/internal/enums"
	"golang.org/x/tools/go/analysis"
)

// Analyzer is strfields.
var Analyzer = &analysis.Analyzer{
	Name: "strfields",
	Doc:  "report plain-string struct fields compared to string literals",
	URL:  "https://github.com/epistemer/neozp/tree/main/tools/lint",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	set := enums.Of(pass.Pkg)
	prefix := enums.ModulePrefix(pass.Pkg.Path())
	for _, f := range pass.Files {
		if enums.Skip(pass.Fset, f) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BinaryExpr:
				if n.Op != token.EQL && n.Op != token.NEQ {
					return true
				}
				if lit := literal(n.Y); lit != nil {
					report(pass, set, prefix, n.X, lit, "compared to")
				} else if lit := literal(n.X); lit != nil {
					report(pass, set, prefix, n.Y, lit, "compared to")
				}
			case *ast.SwitchStmt:
				if n.Tag == nil {
					return true
				}
				for _, s := range n.Body.List {
					cc, ok := s.(*ast.CaseClause)
					if !ok {
						continue
					}
					for _, e := range cc.List {
						if lit := literal(e); lit != nil {
							report(pass, set, prefix, n.Tag, lit, "switched on")
						}
					}
				}
			}
			return true
		})
	}
	return nil, nil
}

func literal(e ast.Expr) *ast.BasicLit {
	for {
		p, ok := e.(*ast.ParenExpr)
		if !ok {
			break
		}
		e = p.X
	}
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return nil
	}
	if v, err := strconv.Unquote(lit.Value); err != nil || v == "" {
		return nil
	}
	return lit
}

func report(pass *analysis.Pass, set *enums.Set, prefix string, x ast.Expr, lit *ast.BasicLit, how string) {
	for {
		p, ok := x.(*ast.ParenExpr)
		if !ok {
			break
		}
		x = p.X
	}
	sel, ok := x.(*ast.SelectorExpr)
	if !ok {
		return
	}
	s, ok := pass.TypesInfo.Selections[sel]
	if !ok || s.Kind() != types.FieldVal {
		return
	}
	field := s.Obj().(*types.Var)
	if field.Pkg() == nil || !enums.InModule(field.Pkg().Path(), prefix) {
		return
	}
	if !enums.IsString(field.Type()) || set.IsEnum(field.Type()) {
		return
	}
	owner := owner(s.Recv())
	if owner == "" {
		return
	}
	// The literal is in the key: a baseline line must not cover a different one
	// written in its place.
	key := fmt.Sprintf("%s.%s %s %s", owner, field.Name(), how, lit.Value)
	pass.Report(analysis.Diagnostic{Pos: lit.Pos(), URL: pass.Analyzer.URL, Category: key,
		Message: fmt.Sprintf("%s %s %s; give the field a declared type with constants", owner+"."+field.Name(), how, lit.Value)})
}

// owner names the struct type that holds the field, through pointers.
func owner(t types.Type) string {
	t = types.Unalias(t)
	if p, ok := t.(*types.Pointer); ok {
		t = types.Unalias(p.Elem())
	}
	if n, ok := t.(*types.Named); ok {
		return n.Obj().Name()
	}
	return ""
}
