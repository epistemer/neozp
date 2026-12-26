// Package enumlit reports string literals that stand in for a declared
// enumeration value.
//
// An enumeration is a defined type whose underlying type is string and
// that has constants, declared in the checked package or in a package it
// imports from its own module. Go converts an untyped string constant to
// such a type without a word, and a value carried as a plain string is
// compared by its text, so a misspelt value compiles. enumlit reports:
//
//   - a literal whose type is an enumeration, outside a const declaration
//     (state == "actve" where state is a State);
//   - a plain-string literal whose text is a declared value, where it is
//     compared (== or !=), switched on, set as a struct field, assigned to
//     a variable or field, returned, or, with -enumlit.args, passed as an
//     argument (s == "active" where s is a string and merchant.Active
//     exists; dir := "sent" where payment.Sent exists).
//
// Under neozp-lint a value declared anywhere in the run counts, not only in
// the packages the checked package imports. The empty string is never
// reported. Generated files are skipped.
package enumlit

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"sort"
	"strconv"
	"strings"

	"github.com/epistemer/neozp/tools/lint/internal/enums"
	"golang.org/x/tools/go/analysis"
)

// Analyzer is enumlit.
var Analyzer = &analysis.Analyzer{
	Name: "enumlit",
	Doc:  "report string literals that stand in for a declared enumeration value",
	URL:  "https://github.com/epistemer/neozp/tree/main/tools/lint",
	Run:  run,
}

var args bool

func init() {
	Analyzer.Flags.BoolVar(&args, "args", false, "also report a plain-string literal equal to a declared value when it is passed as an argument")
}

func run(pass *analysis.Pass) (any, error) {
	set := enums.Of(pass.Pkg)
	for _, obj := range pass.TypesInfo.Defs {
		if c, ok := obj.(*types.Const); ok && c.Parent() != pass.Pkg.Scope() {
			set.AddLocal(c)
		}
	}
	for _, f := range pass.Files {
		if enums.Skip(pass.Fset, f) {
			continue
		}
		var stack []ast.Node
		ast.Inspect(f, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			check(pass, set, n, stack)
			stack = append(stack, n)
			return true
		})
	}
	return nil, nil
}

func check(pass *analysis.Pass, set *enums.Set, n ast.Node, stack []ast.Node) {
	lit, ok := n.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING || len(stack) == 0 {
		return
	}
	v, err := strconv.Unquote(lit.Value)
	if err != nil || v == "" {
		return
	}
	if inConst(stack) {
		return
	}
	t := pass.TypesInfo.TypeOf(lit)
	if t == nil {
		return
	}
	if set.IsEnum(t) {
		pass.Reportf(lit.Pos(), "%s used as %s; use its declared constant", lit.Value, types.TypeString(t, types.RelativeTo(pass.Pkg)))
		return
	}
	if !enums.IsString(t) || len(set.Values[v]) == 0 {
		return
	}
	where := ""
	switch p := parent(stack).(type) {
	case *ast.BinaryExpr:
		if p.Op == token.EQL || p.Op == token.NEQ {
			where = "compared"
		}
	case *ast.CaseClause:
		where = "switched on"
	case *ast.KeyValueExpr:
		if p.Value == ast.Expr(lit) && isStructLit(pass, stack) {
			where = "set as a field"
		}
	case *ast.CallExpr:
		if args && !isConversion(pass, p) {
			where = "passed"
		}
	case *ast.AssignStmt:
		for _, r := range p.Rhs {
			if r == ast.Expr(lit) {
				where = "assigned"
			}
		}
	case *ast.ValueSpec:
		for _, r := range p.Values {
			if r == ast.Expr(lit) {
				where = "assigned"
			}
		}
	case *ast.ReturnStmt:
		where = "returned"
	}
	if where == "" {
		return
	}
	holders := append([]string(nil), set.Values[v]...)
	sort.Strings(holders)
	pass.Report(analysis.Diagnostic{Pos: lit.Pos(), URL: pass.Analyzer.URL, Category: fmt.Sprintf("%s %s as a plain string", lit.Value, where),
		Message: fmt.Sprintf("%s %s as a plain string; %s holds this value", lit.Value, where, strings.Join(holders, " or "))})
}

// parent skips parentheses.
func parent(stack []ast.Node) ast.Node {
	for i := len(stack) - 1; i >= 0; i-- {
		if _, ok := stack[i].(*ast.ParenExpr); !ok {
			return stack[i]
		}
	}
	return nil
}

func inConst(stack []ast.Node) bool {
	for _, n := range stack {
		if g, ok := n.(*ast.GenDecl); ok && g.Tok == token.CONST {
			return true
		}
	}
	return false
}

func isStructLit(pass *analysis.Pass, stack []ast.Node) bool {
	for i := len(stack) - 1; i >= 0; i-- {
		if cl, ok := stack[i].(*ast.CompositeLit); ok {
			t := pass.TypesInfo.TypeOf(cl)
			if t == nil {
				return false
			}
			if p, ok := t.Underlying().(*types.Pointer); ok {
				t = p.Elem()
			}
			_, isStruct := t.Underlying().(*types.Struct)
			return isStruct
		}
	}
	return false
}

func isConversion(pass *analysis.Pass, c *ast.CallExpr) bool {
	tv, ok := pass.TypesInfo.Types[c.Fun]
	return ok && tv.IsType()
}
