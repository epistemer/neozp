// Package i18ntext reports text for people that is written in the code by
// hand, in one language or in several, where a key declared with i18n or
// errors belongs. A person who runs the app cannot change such text, no list
// of translations shows it, and a language added later never gets it.
//
// It reports:
//
//   - a literal with letters of a script other than Latin, Cyrillic say,
//     wherever it stands;
//   - a literal under a language code in a map of texts by language
//     (Text{"ar": ..., "en": "Assets"});
//   - words, a literal or a constant with a space between letters or a
//     capital first letter, passed to a string parameter or set in a string
//     field of the module's own that is named for text people read: name,
//     label, title, text, message, reason, why, detail, description, suggest,
//     note, help, hint, heading, caption, instructions (-i18ntext.names
//     changes the list; a longer name counts by its last word, so
//     DisplayName does). A format given to fmt.Sprintf there counts too;
//   - words passed to i18n.Static, which shows them untranslated;
//   - words in the format of an fmt.Sprintf whose result the module keeps
//     (fmt.Sprintf("Shelf #%d", id)), outside an Error or String method and
//     not given to another module's function, such as a log or a panic. SQL
//     that builds its placeholders (= $%d) is not such words.
//
// A declaration is not reported: the arguments of i18n.Key, errors.Key and
// access.Permission, and an i18n.Locale's name for itself. Generated files,
// and test helper packages (a name ending in "test"), are skipped. Text in a
// templ file is not seen, since templ's output is generated.
package i18ntext

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/epistemer/neozp/tools/lint/internal/enums"
	"github.com/epistemer/neozp/tools/lint/internal/place"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Analyzer is i18ntext.
var Analyzer = &analysis.Analyzer{
	Name: "i18ntext",
	Doc:  "report text for people written by hand instead of a declared key",
	URL:  "https://github.com/epistemer/neozp/tree/main/tools/lint",
	Run:  run,
}

var names string

func init() {
	Analyzer.Flags.StringVar(&names, "names", "name,label,title,text,message,msg,reason,why,detail,description,desc,suggest,note,help,hint,heading,caption,instructions",
		"comma-separated names of the string fields and parameters that hold text people read")
}

// declarers take the default text of a key, or a language's own name.
var declarers = map[string]bool{
	"github.com/epistemer/errors.Key":                   true,
	"github.com/epistemer/i18n.Key":                     true,
	"github.com/epistemer/auth/access.Permission":       true,
	"github.com/epistemer/auth/access.ScopedPermission": true,
}

const (
	staticFunc = "github.com/epistemer/i18n.Static"
	localeType = "github.com/epistemer/i18n.Locale"
)

type checker struct {
	pass   *analysis.Pass
	prefix string
	names  map[string]bool
	done   map[ast.Expr]bool
}

func run(pass *analysis.Pass) (any, error) {
	if enums.IsTestHelper(pass.Pkg) {
		return nil, nil
	}
	c := checker{pass: pass, prefix: enums.ModulePrefix(pass.Pkg.Path()), names: map[string]bool{}, done: map[ast.Expr]bool{}}
	for n := range strings.SplitSeq(names, ",") {
		if n = strings.ToLower(strings.TrimSpace(n)); n != "" {
			c.names[n] = true
		}
	}
	for _, f := range pass.Files {
		if enums.Skip(pass.Fset, f) {
			continue
		}
		ast.Inspect(f, c.visit)
		c.formats(f)
	}
	return nil, nil
}

// formats reports the sentences fmt.Sprintf builds for the module itself.
func (c checker) formats(f *ast.File) {
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv != nil && (fn.Name.Name == "Error" || fn.Name.Name == "String") {
			continue // text for developers
		}
		var stack []ast.Node
		ast.Inspect(d, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			if call, ok := n.(*ast.CallExpr); ok && c.callee(call) == "fmt.Sprintf" && len(call.Args) > 0 && !c.leaves(stack) {
				if text, ok := c.words(call.Args[0]); ok && !placeholder.MatchString(text) {
					c.report(call.Args[0], text, "builds text")
				}
			}
			stack = append(stack, n)
			return true
		})
	}
}

// callee is the called function, as path.Name; "" for a value or a builtin.
func (c checker) callee(call *ast.CallExpr) string {
	if fn, ok := typeutil.Callee(c.pass.TypesInfo, call).(*types.Func); ok && fn.Pkg() != nil {
		return fn.Pkg().Path() + "." + fn.Name()
	}
	return ""
}

// leaves reports whether the expression under stack is an argument of a panic
// or of another module's function.
func (c checker) leaves(stack []ast.Node) bool {
	for i := len(stack) - 1; i >= 0; i-- {
		switch p := stack[i].(type) {
		case *ast.ParenExpr, *ast.BinaryExpr:
		case *ast.CallExpr:
			switch o := typeutil.Callee(c.pass.TypesInfo, p).(type) {
			case *types.Builtin:
				return o.Name() == "panic"
			case *types.Func:
				return o.Pkg() != nil && !enums.InModule(o.Pkg().Path(), c.prefix) && c.callee(p) != staticFunc
			}
			return false
		default:
			return false
		}
	}
	return false
}

func (c checker) visit(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.ImportSpec:
		return false
	case *ast.Field:
		if n.Tag != nil {
			c.done[n.Tag] = true
		}
	case *ast.CallExpr:
		return c.call(n)
	case *ast.CompositeLit:
		return c.composite(n)
	case *ast.AssignStmt:
		if len(n.Lhs) != len(n.Rhs) {
			return true
		}
		for i, l := range n.Lhs {
			if s, ok := ast.Unparen(l).(*ast.SelectorExpr); ok {
				if v, ok := c.pass.TypesInfo.Uses[s.Sel].(*types.Var); ok {
					c.taken(v, n.Rhs[i])
				}
			}
		}
	case *ast.BinaryExpr:
		// Text put together from literals is one text.
		if v, ok := c.constant(n); ok && foreign(v) && c.anyForeign(n) {
			c.report(n, v, "is written in one language")
		}
	case *ast.BasicLit:
		if n.Kind != token.STRING || c.done[n] {
			return true
		}
		if v, err := strconv.Unquote(n.Value); err == nil && foreign(v) {
			c.report(n, v, "is written in one language")
		}
	}
	return true
}

func (c checker) call(n *ast.CallExpr) bool {
	name := c.callee(n)
	if declarers[name] {
		return false
	}
	if name == staticFunc && len(n.Args) == 1 {
		if v, ok := c.words(n.Args[0]); ok {
			c.report(n.Args[0], v, "is shown untranslated")
		}
		return true
	}
	t := c.pass.TypesInfo.TypeOf(n.Fun)
	if t == nil {
		return true
	}
	// Underlying: a function type may have a name.
	sig, ok := t.Underlying().(*types.Signature)
	if !ok {
		return true
	}
	for i, a := range n.Args {
		if i < sig.Params().Len() {
			c.taken(sig.Params().At(i), a)
		}
	}
	return true
}

func (c checker) composite(n *ast.CompositeLit) bool {
	t := c.pass.TypesInfo.TypeOf(n)
	if t == nil {
		return true
	}
	t = place.Elem(t)
	if named, ok := t.(*types.Named); ok && named.Obj().Pkg() != nil &&
		named.Obj().Pkg().Path()+"."+named.Obj().Name() == localeType {
		return false
	}
	switch u := t.Underlying().(type) {
	case *types.Map:
		c.byLanguage(u, n)
	case *types.Struct:
		for i, e := range n.Elts {
			if kv, ok := e.(*ast.KeyValueExpr); ok {
				if id, ok := kv.Key.(*ast.Ident); ok {
					if v, ok := c.pass.TypesInfo.Uses[id].(*types.Var); ok {
						c.taken(v, kv.Value)
					}
				}
			} else if i < u.NumFields() {
				c.taken(u.Field(i), e)
			}
		}
	}
	return true
}

// language is an ISO 639 code, with an optional region or script.
var language = regexp.MustCompile(`^[a-z]{2,3}([_-][A-Za-z]{2,4})?$`)

// common are the languages a map of texts is known by. Other codes count
// beside one of these, because many are also words: id, to, no, is.
var common = map[string]bool{"ar": true, "de": true, "en": true, "es": true, "fa": true, "fr": true, "he": true, "hi": true,
	"it": true, "ja": true, "ko": true, "nl": true, "pl": true, "pt": true, "ru": true, "tr": true, "uk": true, "ur": true, "zh": true}

// byLanguage reports the texts of a map whose every key is a language code.
func (c checker) byLanguage(m *types.Map, n *ast.CompositeLit) {
	if !enums.IsString(m.Key()) || !enums.IsString(m.Elem()) || len(n.Elts) == 0 {
		return
	}
	known := false
	for _, e := range n.Elts {
		kv, ok := e.(*ast.KeyValueExpr)
		if !ok {
			return
		}
		k, ok := c.constant(kv.Key)
		if !ok || !language.MatchString(k) {
			return
		}
		base, _, _ := strings.Cut(strings.ReplaceAll(k, "_", "-"), "-")
		known = known || common[base]
	}
	if !known {
		return
	}
	for _, e := range n.Elts {
		v := e.(*ast.KeyValueExpr).Value
		if text, ok := c.constant(v); ok && strings.ContainsFunc(text, unicode.IsLetter) {
			c.report(v, text, "is written per language")
		}
	}
}

// taken reports words given to a field or parameter of the module's own that
// holds text people read.
func (c checker) taken(v *types.Var, e ast.Expr) {
	if v.Pkg() == nil || !enums.InModule(v.Pkg().Path(), c.prefix) || !c.names[lastWord(v.Name())] {
		return
	}
	if b, ok := types.Unalias(v.Type()).(*types.Basic); !ok || b.Kind() != types.String {
		return
	}
	e = ast.Unparen(e)
	if call, ok := e.(*ast.CallExpr); ok && len(call.Args) > 0 {
		if fn, ok := typeutil.Callee(c.pass.TypesInfo, call).(*types.Func); ok && fn.FullName() == "fmt.Sprintf" {
			e = call.Args[0]
		}
	}
	if text, ok := c.words(e); ok {
		c.report(e, text, "is given as "+v.Name())
	}
}

func (c checker) report(e ast.Expr, text, how string) {
	e = ast.Unparen(e)
	if c.done[e] {
		return
	}
	// Its pieces are the same text.
	ast.Inspect(e, func(n ast.Node) bool {
		if x, ok := n.(ast.Expr); ok {
			c.done[x] = true
		}
		return true
	})
	msg := fmt.Sprintf("%q %s", text, how)
	c.pass.Report(analysis.Diagnostic{Pos: e.Pos(), End: e.End(), URL: c.pass.Analyzer.URL, Category: msg, Message: msg + "; declare it with i18n.Key, or errors.Key for a refusal"})
}

// anyForeign reports whether a literal in e has foreign letters. A constant
// used in e is reported where it is declared.
func (c checker) anyForeign(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			v, err := strconv.Unquote(lit.Value)
			found = found || err == nil && foreign(v)
		}
		return !found
	})
	return found
}

func (c checker) constant(e ast.Expr) (string, bool) {
	tv, ok := c.pass.TypesInfo.Types[e]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(tv.Value), true
}

// words is a constant that reads as words, not as an identifier.
func (c checker) words(e ast.Expr) (string, bool) {
	v, ok := c.constant(e)
	return v, ok && (sentence.MatchString(verb.ReplaceAllString(v, "%")) || foreign(v))
}

var (
	sentence = regexp.MustCompile(`^\p{Lu}\p{Ll}|\p{L}[,.;:']* +[%#(\p{L}]`)
	// verb is a formatting verb, whose letter is no word's.
	verb = regexp.MustCompile(`%[-+# 0]*[0-9]*(\.[0-9]*)?[a-zA-Z]`)
	// placeholder is a numbered placeholder being built into SQL.
	placeholder = regexp.MustCompile(`[=<>(]\s*\$%d`)
)

// foreign reports whether v has a letter outside the Latin script. Greek is
// left out: its letters are units and symbols, such as ohm's omega.
func foreign(v string) bool {
	return strings.ContainsFunc(v, func(r rune) bool {
		return unicode.IsLetter(r) && !unicode.In(r, unicode.Latin, unicode.Common, unicode.Greek)
	})
}

// lastWord is the last word of a camel-case name, in lower case: title for
// PageTitle and for HTMLTitle.
func lastWord(name string) string {
	r := []rune(name)
	for i := len(r) - 1; i > 0; i-- {
		if unicode.IsUpper(r[i]) && (!unicode.IsUpper(r[i-1]) || i+1 < len(r) && unicode.IsLower(r[i+1])) {
			return strings.ToLower(string(r[i:]))
		}
	}
	return strings.ToLower(name)
}
