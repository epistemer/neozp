// Command apisurface prints the exported API of the Go packages under a
// folder, one declaration per line, sorted, without comments or bodies.
// Two runs give the same bytes for the same API, so tools/agents/check can
// tell whether a change touched the API by comparing two runs.
//
//	apisurface DIR
//
// It reads source only (no build, no module download). It skips internal,
// testdata, vendor, examples, spikes and hidden folders, test files, main packages and files
// that are never built (//go:build ignore). Unexported struct fields are
// left out, so changing them is not an API change.
package main

import (
	"bytes"
	"fmt"
	"go/ast"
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
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: apisurface DIR")
		os.Exit(2)
	}
	lines, err := Surface(os.Args[1])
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
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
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
		prefix := filepath.ToSlash(rel) + ": "
		for _, decl := range f.Decls {
			for _, l := range declLines(fset, decl) {
				out = append(out, prefix+l)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return dedupe(out), nil
}

func ignored(f *ast.File) bool {
	for _, cg := range f.Comments {
		if cg.Pos() >= f.Package {
			break
		}
		for _, c := range cg.List {
			if strings.HasPrefix(c.Text, "//go:build") && strings.Contains(c.Text, "ignore") {
				return true
			}
		}
	}
	return false
}

func declLines(fset *token.FileSet, decl ast.Decl) []string {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		if !d.Name.IsExported() || (d.Recv != nil && !exportedRecv(d.Recv)) {
			return nil
		}
		fn := *d
		fn.Doc, fn.Body = nil, nil
		return []string{render(fset, &fn)}
	case *ast.GenDecl:
		var out []string
		for _, spec := range d.Specs {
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
				for i, n := range s.Names {
					if !n.IsExported() {
						continue
					}
					l := d.Tok.String() + " " + n.Name
					if s.Type != nil {
						l += " " + render(fset, s.Type)
					}
					if d.Tok == token.CONST && i < len(s.Values) {
						l += " = " + render(fset, s.Values[i])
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

// stripType drops unexported struct fields and all field comments.
func stripType(t ast.Expr) ast.Expr {
	st, ok := t.(*ast.StructType)
	if !ok {
		return t
	}
	var kept []*ast.Field
	for _, f := range st.Fields.List {
		g := *f
		g.Doc, g.Comment = nil, nil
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
