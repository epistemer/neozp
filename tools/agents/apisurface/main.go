// Command apisurface prints the exported API of the Go packages under a
// folder, one declaration per line, sorted, without comments or bodies.
// Two runs give the same bytes for the same API, so tools/agents/check can
// tell whether a change touched the API by comparing two runs.
//
//	apisurface DIR
//	apisurface -unknown SKILL.md [-ignore FILE] DIR
//
// With -unknown it prints, one a line, each pkg.Name and Type.Name the skill
// names that the packages under DIR don't declare (see Unknown), and exits 1
// when there is any.
//
// It reads source only (no build, no module download). It skips internal,
// testdata, vendor, examples, spikes and hidden folders, test files, main
// packages and files that are never built (//go:build ignore). Each line
// starts with the folder, the package name and the file's build
// constraint, if any, so a renamed package or a symbol that leaves one
// platform shows. Constants carry their place in a const block and the
// type and value they repeat from the line above (iota), and variables
// without a type carry their value. Unexported struct fields, comments and
// receiver names are left out, so changing them is not an API change.
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/build/constraint"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) >= 3 && args[0] == "-unknown" {
		os.Exit(unknownMain(args[1:]))
	}
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: apisurface DIR\n       apisurface -unknown SKILL.md [-ignore FILE] DIR")
		os.Exit(2)
	}
	lines, err := Surface(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, "apisurface:", err)
		os.Exit(1)
	}
	for _, l := range lines {
		fmt.Println(l)
	}
}

// Surface returns the exported declarations of the packages under root.
func Surface(root string) ([]string, error) {
	var out []string
	err := walk(root, func(fset *token.FileSet, path, rel string, f *ast.File) {
		prefix := rel + " package " + f.Name.Name
		c := buildConstraint(f)
		if fc := fileConstraint(filepath.Base(path)); fc != "" {
			if c == "" || c == fc {
				c = fc
			} else {
				c = fc + " && (" + c + ")"
			}
		}
		if c != "" {
			prefix += " [" + c + "]"
		}
		prefix += ": "
		for _, decl := range f.Decls {
			for _, l := range declLines(fset, decl) {
				out = append(out, prefix+l)
			}
		}
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return dedupe(out), nil
}

// walk calls fn for each Go file under root that is part of the API: not a
// test, not in a skipped folder, not package main, not never built. rel is
// the file's folder relative to root, with slashes.
func walk(root string, fn func(fset *token.FileSet, path, rel string, f *ast.File)) error {
	fset := token.NewFileSet()
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && (name == "internal" || name == "testdata" || name == "vendor" ||
				name == "examples" || name == "spikes" ||
				strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		if f.Name.Name == "main" || ignored(f) {
			return nil
		}
		rel, _ := filepath.Rel(root, filepath.Dir(path))
		fn(fset, path, filepath.ToSlash(rel), f)
		return nil
	})
}

func buildConstraint(f *ast.File) string {
	for _, cg := range f.Comments {
		if cg.Pos() >= f.Package {
			break
		}
		for _, c := range cg.List {
			if constraint.IsGoBuild(c.Text) {
				if x, err := constraint.Parse(c.Text); err == nil {
					return x.String()
				}
			}
		}
	}
	return ""
}

// ignored reports a file that no build includes: its constraint names the
// tag "ignore" and no choice of the other tags, with "ignore" unset,
// satisfies it. A constraint that doesn't name "ignore" never hides a file.
func ignored(f *ast.File) bool {
	c := buildConstraint(f)
	if c == "" {
		return false
	}
	x, err := constraint.Parse("//go:build " + c)
	if err != nil {
		return false
	}
	var tags []string
	named := false
	seen := map[string]bool{}
	var walk func(constraint.Expr)
	walk = func(e constraint.Expr) {
		switch e := e.(type) {
		case *constraint.TagExpr:
			if e.Tag == "ignore" {
				named = true
			} else if !seen[e.Tag] {
				seen[e.Tag] = true
				tags = append(tags, e.Tag)
			}
		case *constraint.NotExpr:
			walk(e.X)
		case *constraint.AndExpr:
			walk(e.X)
			walk(e.Y)
		case *constraint.OrExpr:
			walk(e.X)
			walk(e.Y)
		}
	}
	walk(x)
	if !named || len(tags) > 16 {
		return false
	}
	for mask := 0; mask < 1<<len(tags); mask++ {
		on := map[string]bool{}
		for i, t := range tags {
			on[t] = mask&(1<<i) != 0
		}
		if x.Eval(func(t string) bool { return t != "ignore" && on[t] }) {
			return false
		}
	}
	return true
}

// fileConstraint is the build constraint a file's name implies
// (x_linux.go, x_windows_amd64.go), or "".
func fileConstraint(name string) string {
	parts := strings.Split(strings.TrimSuffix(name, ".go"), "_")
	if len(parts) < 2 {
		return ""
	}
	last := parts[len(parts)-1]
	if knownArch[last] {
		if len(parts) >= 3 && knownOS[parts[len(parts)-2]] {
			return parts[len(parts)-2] + " && " + last
		}
		return last
	}
	if knownOS[last] {
		return last
	}
	return ""
}

var knownOS = map[string]bool{"aix": true, "android": true, "darwin": true, "dragonfly": true, "freebsd": true, "hurd": true, "illumos": true, "ios": true, "js": true, "linux": true, "nacl": true, "netbsd": true, "openbsd": true, "plan9": true, "solaris": true, "wasip1": true, "windows": true, "zos": true}

var knownArch = map[string]bool{"386": true, "amd64": true, "arm": true, "arm64": true, "loong64": true, "mips": true, "mips64": true, "mips64le": true, "mipsle": true, "ppc64": true, "ppc64le": true, "riscv64": true, "s390x": true, "sparc64": true, "wasm": true}

// mentionsIota reports whether an expression uses iota, so its constant's
// value depends on its place in the block.
func mentionsIota(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == "iota" {
			found = true
		}
		return !found
	})
	return found
}

func declLines(fset *token.FileSet, decl ast.Decl) []string {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		if !d.Name.IsExported() || (d.Recv != nil && !exportedRecv(d.Recv)) {
			return nil
		}
		fn := *d
		fn.Doc, fn.Body = nil, nil
		if d.Recv != nil {
			recv := *d.Recv
			recv.List = nil
			for _, f := range d.Recv.List {
				g := *f
				g.Names = nil
				recv.List = append(recv.List, &g)
			}
			fn.Recv = &recv
		}
		return []string{render(fset, &fn)}
	case *ast.GenDecl:
		var out []string
		var lastType ast.Expr
		var lastValues []ast.Expr
		for idx, spec := range d.Specs {
			switch s := spec.(type) {
			case *ast.TypeSpec:
				if !s.Name.IsExported() {
					continue
				}
				ts := *s
				ts.Doc, ts.Comment = nil, nil
				ts.Type = stripType(s.Type)
				out = append(out, "type "+render(fset, &ts))
			case *ast.ValueSpec:
				typ, values := s.Type, s.Values
				if d.Tok == token.CONST && typ == nil && len(values) == 0 {
					typ, values = lastType, lastValues // implicit repetition
				}
				if d.Tok == token.CONST {
					lastType, lastValues = typ, values
				}
				for i, n := range s.Names {
					if !n.IsExported() {
						continue
					}
					l := d.Tok.String() + " " + n.Name
					if typ != nil {
						l += " " + render(fset, typ)
					}
					if d.Tok == token.CONST && i < len(values) {
						l += " = " + render(fset, values[i])
						if mentionsIota(values[i]) {
							l += fmt.Sprintf(" (line %d of its block)", idx)
						}
					} else if d.Tok == token.VAR && typ == nil && i < len(values) {
						l += " = " + render(fset, values[i])
					}
					out = append(out, l)
				}
			}
		}
		return out
	}
	return nil
}

func exportedRecv(fl *ast.FieldList) bool {
	if len(fl.List) == 0 {
		return false
	}
	t := fl.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
		case *ast.IndexExpr:
			t = x.X
		case *ast.IndexListExpr:
			t = x.X
		case *ast.ParenExpr:
			t = x.X
		case *ast.Ident:
			return x.IsExported()
		default:
			return false
		}
	}
}

// stripType drops unexported struct fields and all field and method
// comments.
func stripType(t ast.Expr) ast.Expr {
	if it, ok := t.(*ast.InterfaceType); ok {
		var methods []*ast.Field
		for _, f := range it.Methods.List {
			g := *f
			g.Doc, g.Comment = nil, nil
			methods = append(methods, &g)
		}
		return &ast.InterfaceType{Interface: it.Interface, Methods: &ast.FieldList{List: methods}}
	}
	switch x := t.(type) {
	case *ast.StarExpr:
		return &ast.StarExpr{Star: x.Star, X: stripType(x.X)}
	case *ast.ArrayType:
		return &ast.ArrayType{Lbrack: x.Lbrack, Len: x.Len, Elt: stripType(x.Elt)}
	case *ast.MapType:
		return &ast.MapType{Map: x.Map, Key: stripType(x.Key), Value: stripType(x.Value)}
	}
	st, ok := t.(*ast.StructType)
	if !ok {
		return t
	}
	var kept []*ast.Field
	for _, f := range st.Fields.List {
		g := *f
		g.Doc, g.Comment = nil, nil
		g.Type = stripType(f.Type)
		if len(f.Names) == 0 { // embedded
			kept = append(kept, &g)
			continue
		}
		var names []*ast.Ident
		for _, n := range f.Names {
			if n.IsExported() {
				names = append(names, n)
			}
		}
		if len(names) > 0 {
			g.Names = names
			kept = append(kept, &g)
		}
	}
	return &ast.StructType{Struct: st.Struct, Fields: &ast.FieldList{List: kept}}
}

func render(fset *token.FileSet, n any) string {
	var b bytes.Buffer
	if err := printer.Fprint(&b, fset, n); err != nil {
		return fmt.Sprintf("<%v>", err)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func dedupe(s []string) []string {
	out := s[:0]
	for i, l := range s {
		if i == 0 || l != s[i-1] {
			out = append(out, l)
		}
	}
	return out
}
