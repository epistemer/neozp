// Package budget reports every string literal that no other rule accounts
// for. The other checks look for shapes someone has seen before: a declared
// value written again, a map key, a constant without a type. budget is for
// the shape no one has thought of yet. Each literal it reports is either
// given a declaration or read by a person and left in the app's baseline, so
// a new one is always looked at.
//
// A literal passes when its place says what it is:
//
//   - a const declaration (plainconsts and enumlit judge those), a struct tag
//     or an import;
//   - an argument to, or a field or key of a type of, a package outside the
//     module: a format, a log line, a query, a header's name. That package's
//     API takes a string, or the []string or []byte the literal stands in. An argument of fmt.Sprintf, fmt.Sprint or
//     strings.Join is not such a place when the text reads as a key and not
//     as a sentence ("payment:%d:capture"), because what comes out is a value
//     of the app's own. Nor is one of a type parameter, as slices.Contains
//     has: it is compared with the app's own values;
//   - text with no letter in it (", ", "0").
//
// What is left is a literal the module gives itself: an argument of its own
// functions, a field of its own structs, an element, a map's value, a result,
// a variable, a comparison, or a piece joined to other text. neozp-lint
// leaves out those another check reports in the same place. Generated files,
// and test helper packages (a name ending in "test"), are skipped.
package budget

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/epistemer/neozp/tools/lint/internal/enums"
	places "github.com/epistemer/neozp/tools/lint/internal/place"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Name is budget's name, by which neozp-lint knows to leave out what another
// check reports.
const Name = "budget"

// Analyzer is budget.
var Analyzer = &analysis.Analyzer{
	Name: Name,
	Doc:  "report string literals that no other rule accounts for",
	URL:  "https://github.com/epistemer/neozp/tree/main/tools/lint",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	if enums.IsTestHelper(pass.Pkg) {
		return nil, nil
	}
	prefix := enums.ModulePrefix(pass.Pkg.Path())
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
			switch n := n.(type) {
			case *ast.ImportSpec:
				return false
			case *ast.GenDecl:
				if n.Tok == token.CONST {
					return false
				}
			case *ast.BasicLit:
				if n.Kind == token.STRING {
					check(pass, prefix, n, stack)
				}
			}
			stack = append(stack, n)
			return true
		})
	}
	return nil, nil
}

func check(pass *analysis.Pass, prefix string, lit *ast.BasicLit, stack []ast.Node) {
	text, err := strconv.Unquote(lit.Value)
	if err != nil || !strings.ContainsFunc(text, unicode.IsLetter) {
		return
	}
	where := place(pass, prefix, text, lit, stack)
	if where == "" {
		return
	}
	// Quoted again, on one line: a baseline holds a finding a line.
	short := strconv.Quote(text)
	if r := []rune(text); len(r) > 60 {
		short = strconv.Quote(string(r[:60]) + "…")
	}
	msg := short + " " + where
	pass.Report(analysis.Diagnostic{Pos: lit.Pos(), URL: pass.Analyzer.URL, Category: msg,
		Message: msg + "; no rule says what it is: declare it, or have it reviewed into the baseline"})
}

// place says where a literal stands, or "" where its place accounts for it.
func place(pass *analysis.Pass, prefix, text string, lit ast.Expr, stack []ast.Node) string {
	e := lit
	for i := len(stack) - 1; i >= 0; i-- {
		switch p := stack[i].(type) {
		case *ast.ParenExpr:
			e = p
			continue
		case *ast.BinaryExpr:
			if p.Op != token.ADD {
				return "is compared"
			}
			// What the joined text is given to decides.
			if w := place(pass, prefix, text, p, stack[:i]); w != "" {
				return "is joined to other text"
			}
			return ""
		case *ast.Field:
			return ""
		case *ast.CallExpr:
			return argument(pass, prefix, text, p, e, stack[:i])
		case *ast.KeyValueExpr, *ast.CompositeLit:
			return held(pass, prefix, text, stack[:i+1], e)
		case *ast.CaseClause:
			return "is switched on"
		case *ast.ReturnStmt:
			return "is returned"
		case *ast.IndexExpr:
			if places.Outside(pass.TypesInfo.TypeOf(p.X), prefix) {
				return ""
			}
			return "is an index"
		case *ast.AssignStmt:
			if places.Assigned(pass, prefix, p, e) {
				return ""
			}
			return "is assigned"
		case *ast.SendStmt, *ast.ValueSpec:
			return "is assigned"
		default:
			return "stands alone"
		}
	}
	return ""
}

// key is text put together as an identifier: no space, and a separator or a
// verb in it.
var key = regexp.MustCompile(`^[^\s]*[:._|/#%-][^\s]*$`)

var builders = map[string]bool{"fmt.Sprintf": true, "fmt.Sprint": true, "strings.Join": true}

func argument(pass *analysis.Pass, prefix, text string, call *ast.CallExpr, e ast.Expr, stack []ast.Node) string {
	if tv, ok := pass.TypesInfo.Types[call.Fun]; ok && tv.IsType() {
		// []byte("ok") is judged by what takes the bytes.
		if places.Outside(tv.Type, prefix) || places.Unnamed(tv.Type) && places.Given(pass, prefix, call, stack) {
			return ""
		}
		return "is converted"
	}
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok {
		if _, builtin := typeutil.Callee(pass.TypesInfo, call).(*types.Builtin); builtin {
			return "" // append and panic: what is appended to is typed, and a panic's text is for developers
		}
		return "is passed"
	}
	if fn.Pkg() == nil || !enums.InModule(fn.Pkg().Path(), prefix) {
		if key.MatchString(text) && builds(pass, []ast.Node{call}) {
			return "builds a key"
		}
		if places.Generic(pass, fn, call, e) {
			return "is passed to " + fn.Name()
		}
		return ""
	}
	// The call's own signature: in Shelf.Put(s, "tools") the receiver is its
	// first parameter.
	sig, ok := pass.TypesInfo.TypeOf(call.Fun).Underlying().(*types.Signature)
	for i, a := range call.Args {
		if ok && a == e && sig.Params().Len() > 0 {
			if v := sig.Params().At(min(i, sig.Params().Len()-1)); v.Name() != "" {
				return "is passed as " + v.Name() + " to " + fn.Name()
			}
		}
	}
	return "is passed to " + fn.Name()
}

func held(pass *analysis.Pass, prefix, text string, stack []ast.Node, e ast.Expr) string {
	field, elem := "", e
	for i := len(stack) - 1; i >= 0; i-- {
		switch p := stack[i].(type) {
		case *ast.KeyValueExpr:
			if id, ok := p.Key.(*ast.Ident); ok && p.Value == e {
				field = id.Name
			}
			elem = p
		case *ast.CompositeLit:
			if places.Held(pass, prefix, p, elem, stack[:i]) {
				if key.MatchString(text) && builds(pass, stack[:i]) {
					return "builds a key"
				}
				return ""
			}
			if _, ok := places.Elem(pass.TypesInfo.TypeOf(p)).Underlying().(*types.Struct); ok && field != "" {
				return "is set as " + field
			}
			return "is an element"
		}
	}
	return "is an element"
}

// builds reports whether the innermost node of stack, past parentheses and
// conversions such as []string(...), calls a function that puts text together.
func builds(pass *analysis.Pass, stack []ast.Node) bool {
	for i := len(stack) - 1; i >= 0; i-- {
		switch p := stack[i].(type) {
		case *ast.ParenExpr:
			continue
		case *ast.CallExpr:
			if tv := pass.TypesInfo.Types[p.Fun]; tv.IsType() && places.Unnamed(tv.Type) {
				continue
			}
			fn, ok := typeutil.Callee(pass.TypesInfo, p).(*types.Func)
			return ok && fn.Pkg() != nil && builders[fn.Pkg().Path()+"."+fn.Name()]
		}
		return false
	}
	return false
}
