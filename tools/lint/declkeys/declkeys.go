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
// fact. The declaring call itself, and generated files, are not reported, nor
// is a constant of a defined type that has the text of a key declared out of
// the package's reach: it declares a value of its own.
//
// Where the checks read tests (neozp-lint -tests), a literal that copies the
// whole text of a declared value is reported too, such as "the shop is closed"
// where errors.Key("errors.shop.closed", "the shop is closed") exists: a test
// that looks for a page's words fails, far from the cause, when somebody words
// them better. A text of one word is left out, since a test's own data has the
// same words.
package declkeys

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"strconv"
	"strings"
	"unicode"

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

// worded are those of Declarers whose second argument is text people read.
var worded = map[string]bool{
	"github.com/epistemer/errors.Key":                   true,
	"github.com/epistemer/i18n.Key":                     true,
	"github.com/epistemer/auth/access.Permission":       true,
	"github.com/epistemer/auth/access.ScopedPermission": true,
}

// Known holds keys declared anywhere in the program being checked, by
// packages the checked one may not import. A driver that sees the whole
// program, such as neozp-lint, fills it from a first run's facts, so a
// package that compares a key it never imports, a sign of the same bug, is
// reported too. It is empty under go vet.
var Known = map[string]string{}

// KnownTexts holds the declared texts, as Known does the keys. It counts only
// where the checks read tests.
var KnownTexts = map[string]string{}

// Keys is the keys a package declares: key -> the declaring value and
// function, such as "pricing.ErrNoTermsYet (errors.Key)". Texts is the same
// for the texts of more than one word that go with the keys.
type Keys struct{ M, Texts map[string]string }

// AFact marks Keys as a fact.
func (*Keys) AFact() {}

func (k *Keys) String() string { return fmt.Sprintf("%d keys", len(k.M)) }

func run(pass *analysis.Pass) (any, error) {
	own, ownTexts := map[string]string{}, map[string]string{}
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
			by := holder(pass, f, call) + " (" + fn.Pkg().Name() + "." + fn.Name() + ")"
			if key := text(pass, lit); key != "" {
				own[key] = by
			}
			if len(call.Args) > 1 && worded[fn.Pkg().Path()+"."+fn.Name()] {
				if lit, ok := call.Args[1].(*ast.BasicLit); ok {
					declaring[lit] = true
				}
				if t := text(pass, call.Args[1]); sentence(t) {
					ownTexts[t] = by
				}
			}
			return true
		})
	}
	if len(own) > 0 {
		pass.ExportPackageFact(&Keys{M: own, Texts: ownTexts})
	}
	near, nearTexts := map[string]string{}, map[string]string{} // what the package or one that it imports declares
	for _, pf := range pass.AllPackageFacts() {
		if k, ok := pf.Fact.(*Keys); ok {
			maps.Copy(near, k.M)
			maps.Copy(nearTexts, k.Texts)
		}
	}
	maps.Copy(near, own)
	maps.Copy(nearTexts, ownTexts)
	if len(near) == 0 && len(Known) == 0 {
		return nil, nil
	}
	for _, f := range pass.Files {
		if enums.Skip(pass.Fset, f) {
			continue
		}
		typed := typedConsts(pass, f)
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
			h, ok := near[v]
			if !ok && !typed[lit] {
				h, ok = Known[v]
			}
			if ok {
				pass.Report(analysis.Diagnostic{Pos: lit.Pos(), URL: pass.Analyzer.URL, Category: lit.Value + " repeats a declared key",
					Message: fmt.Sprintf("%s repeats the key declared by %s; use the declared value", lit.Value, h)})
				return true
			}
			if h, ok = nearTexts[v]; !ok {
				h, ok = KnownTexts[v]
			}
			if ok && enums.Tests {
				pass.Report(analysis.Diagnostic{Pos: lit.Pos(), URL: pass.Analyzer.URL, Category: lit.Value + " copies a declared text",
					Message: fmt.Sprintf("%s copies the text declared by %s; ask the declared value for it", lit.Value, h)})
			}
			return true
		})
	}
	return nil, nil
}

// text is the value of a string constant, "" for anything else.
func text(pass *analysis.Pass, e ast.Expr) string {
	if tv := pass.TypesInfo.Types[e]; tv.Value != nil && tv.Value.Kind() == constant.String {
		return constant.StringVal(tv.Value)
	}
	return ""
}

// sentence reports whether t has more than one word, a format's verbs apart:
// "%s: %s" and "Total" say nothing about where they come from.
func sentence(t string) bool {
	n := 0
	for w := range strings.FieldsSeq(t) {
		if !strings.HasPrefix(w, "%") && strings.ContainsFunc(w, unicode.IsLetter) {
			n++
		}
	}
	return n > 1
}

// typedConsts are the literals of f that declare a constant of a defined string
// type. Such a constant is a declared value itself, of another kind: the action
// "orders.delete" isn't the permission of the page that has the same key, and
// each is renamed alone. So it repeats a key only when the package could have
// used the key's own value (a package in reach declares it), and not when the
// texts are the same and nothing more.
func typedConsts(pass *analysis.Pass, f *ast.File) map[*ast.BasicLit]bool {
	out := map[*ast.BasicLit]bool{}
	for _, d := range f.Decls {
		gen, ok := d.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			vs := spec.(*ast.ValueSpec)
			for i, v := range vs.Values {
				if i >= len(vs.Names) {
					break
				}
				c := pass.TypesInfo.Defs[vs.Names[i]]
				if c == nil {
					continue
				}
				if _, ok := types.Unalias(c.Type()).(*types.Named); !ok {
					continue
				}
				if call, ok := v.(*ast.CallExpr); ok && len(call.Args) == 1 {
					v = call.Args[0] // Action("orders.pack")
				}
				if lit, ok := v.(*ast.BasicLit); ok {
					out[lit] = true
				}
			}
		}
	}
	return out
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
