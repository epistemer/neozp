// Package declkeys reports string literals that repeat the key of a value
// declared with a neozp declaring function, such as the text
// "errors.pricing.no_terms" where pricing.ErrNoTermsYet =
// errors.Key("errors.pricing.no_terms", ...) exists. Code that compares
// or maps by the key's text breaks silently when the key is renamed; use
// the declared value (errors.Is, a map keyed by the value) instead.
//
// The declaring functions are those of errors, i18n, auth/access, auth,
// audit, jobs and files that take the key as their first argument; a
// package's declarations are passed to the packages that import it as a
// fact. The declaring call itself, and generated files, are not reported.
package declkeys

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"

	"github.com/epistemer/neozp/tools/lint/internal/enums"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Analyzer is declkeys.
var Analyzer = &analysis.Analyzer{
	Name:      "declkeys",
	Doc:       "report string literals that repeat the key of a declared value",
	URL:       "https://github.com/epistemer/neozp/tree/main/tools/lint",
	Run:       run,
	FactTypes: []analysis.Fact{new(Keys)},
}

// Declarers are the functions whose first argument is a declared key, by
// package path and name.
var Declarers = map[string]bool{
	"github.com/epistemer/errors.Key":                   true,
	"github.com/epistemer/i18n.Key":                     true,
	"github.com/epistemer/auth/access.Permission":       true,
	"github.com/epistemer/auth/access.ScopedPermission": true,
	"github.com/epistemer/auth.DeclareAct":              true,
	"github.com/epistemer/audit.DeclareAction":          true,
	"github.com/epistemer/audit.DeclareActorKind":       true,
	"github.com/epistemer/audit.DeclareSubjectType":     true,
	"github.com/epistemer/jobs.Declare":                 true,
	"github.com/epistemer/files.DeclareScopeKind":       true,
	"github.com/epistemer/messages/inbox.DeclareKind":   true,
	"github.com/epistemer/cfgx/store.NewKey":            true,
}

// Known holds keys declared anywhere in the program being checked, by
// packages the checked one may not import. A driver that sees the whole
// program, such as neozp-lint, fills it from a first run's facts, so a
// package that compares a key it never imports, a sign of the same bug, is
// reported too. It is empty under go vet.
var Known = map[string]string{}

// Keys is the keys a package declares: key -> the declaring value and
// function, such as "pricing.ErrNoTermsYet (errors.Key)".
type Keys struct{ M map[string]string }

// AFact marks Keys as a fact.
func (*Keys) AFact() {}

func (k *Keys) String() string { return fmt.Sprintf("%d keys", len(k.M)) }

func run(pass *analysis.Pass) (any, error) {
	own := map[string]string{}
	declaring := map[*ast.BasicLit]bool{}
	for _, f := range pass.Files {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
			if !ok || fn.Pkg() == nil || !Declarers[fn.Pkg().Path()+"."+fn.Name()] {
				return true
			}
			lit, ok := call.Args[0].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			declaring[lit] = true
			if tv, ok := pass.TypesInfo.Types[lit]; ok && tv.Value != nil && tv.Value.Kind() == constant.String {
				own[constant.StringVal(tv.Value)] = holder(pass, f, call) + " (" + fn.Pkg().Name() + "." + fn.Name() + ")"
			}
			return true
		})
	}
	if len(own) > 0 {
		pass.ExportPackageFact(&Keys{M: own})
	}
	all := map[string]string{}
	for key, h := range Known {
		all[key] = h
	}
	for _, pf := range pass.AllPackageFacts() {
		if k, ok := pf.Fact.(*Keys); ok {
			for key, h := range k.M {
				all[key] = h
			}
		}
	}
	for key, h := range own {
		all[key] = h
	}
	if len(all) == 0 {
		return nil, nil
	}
	for _, f := range pass.Files {
		if enums.Skip(pass.Fset, f) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if fl, ok := n.(*ast.Field); ok && fl.Tag != nil {
				declaring[fl.Tag] = true
			}
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING || declaring[lit] {
				return true
			}
			v, err := strconv.Unquote(lit.Value)
			if err != nil {
				return true
			}
			if h, ok := all[v]; ok {
				pass.Report(analysis.Diagnostic{Pos: lit.Pos(), URL: pass.Analyzer.URL, Category: lit.Value + " repeats a declared key",
					Message: fmt.Sprintf("%s repeats the key declared by %s; use the declared value", lit.Value, h)})
			}
			return true
		})
	}
	return nil, nil
}

// holder names what a declaring call is assigned to, such as
// pricing.ErrNoTermsYet, or the package alone.
func holder(pass *analysis.Pass, f *ast.File, call *ast.CallExpr) string {
	name := pass.Pkg.Name()
	ast.Inspect(f, func(n ast.Node) bool {
		vs, ok := n.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for i, v := range vs.Values {
			if v == ast.Expr(call) && i < len(vs.Names) {
				name = pass.Pkg.Name() + "." + vs.Names[i].Name
				return false
			}
		}
		return true
	})
	return name
}
