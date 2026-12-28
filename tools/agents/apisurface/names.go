package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"os"
	"sort"
	"strings"
)

// API holds what the packages under a folder declare, for Unknown: the
// exported top-level names of each package (by package name), and the
// exported members of each exported type (methods, struct fields,
// interface methods; by type name, across packages).
type API struct {
	Pkgs    map[string]map[string]bool
	Members map[string]map[string]bool
}

// Names reads the API of the packages under root, with the same files as
// Surface.
func Names(root string) (API, error) {
	api := API{Pkgs: map[string]map[string]bool{}, Members: map[string]map[string]bool{}}
	embeds := map[string][]string{} // type -> embedded type names, for promoted members
	add := func(m map[string]map[string]bool, k, v string) {
		if m[k] == nil {
			m[k] = map[string]bool{}
		}
		m[k][v] = true
	}
	err := walk(root, func(_ *token.FileSet, _, _ string, f *ast.File) {
		pkg := f.Name.Name
		if api.Pkgs[pkg] == nil {
			api.Pkgs[pkg] = map[string]bool{}
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !d.Name.IsExported() {
					continue
				}
				if d.Recv == nil {
					add(api.Pkgs, pkg, d.Name.Name)
				} else if t := recvName(d.Recv); t != "" {
					add(api.Members, t, d.Name.Name)
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if !s.Name.IsExported() {
							continue
						}
						add(api.Pkgs, pkg, s.Name.Name)
						if api.Members[s.Name.Name] == nil {
							api.Members[s.Name.Name] = map[string]bool{}
						}
						members, embedded := typeMembers(s.Type)
						for _, m := range members {
							add(api.Members, s.Name.Name, m)
						}
						embeds[s.Name.Name] = append(embeds[s.Name.Name], embedded...)
					case *ast.ValueSpec:
						for _, n := range s.Names {
							if n.IsExported() {
								add(api.Pkgs, pkg, n.Name)
							}
						}
					}
				}
			}
		}
	})
	// Promote the members of embedded types, through any depth.
	for changed := true; changed; {
		changed = false
		for t, list := range embeds {
			for _, e := range list {
				for m := range api.Members[e] {
					if !api.Members[t][m] {
						add(api.Members, t, m)
						changed = true
					}
				}
			}
		}
	}
	return api, err
}

func recvName(fl *ast.FieldList) string {
	if len(fl.List) == 0 {
		return ""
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
			if x.IsExported() {
				return x.Name
			}
			return ""
		default:
			return ""
		}
	}
}

// typeMembers lists a type's exported fields (embedded ones by their type
// name) and interface methods, and the names of the types it embeds.
func typeMembers(t ast.Expr) (out, embedded []string) {
	var list *ast.FieldList
	switch x := t.(type) {
	case *ast.StructType:
		list = x.Fields
	case *ast.InterfaceType:
		list = x.Methods
	}
	if list == nil {
		return nil, nil
	}
	for _, f := range list.List {
		if len(f.Names) == 0 {
			if n := embeddedName(f.Type); n != "" {
				out = append(out, n)
				embedded = append(embedded, n)
			}
			continue
		}
		for _, n := range f.Names {
			if n.IsExported() {
				out = append(out, n.Name)
			}
		}
	}
	return out, embedded
}

func embeddedName(t ast.Expr) string {
	switch x := t.(type) {
	case *ast.StarExpr:
		return embeddedName(x.X)
	case *ast.SelectorExpr:
		return x.Sel.Name
	case *ast.Ident:
		return x.Name
	case *ast.IndexExpr:
		return embeddedName(x.X)
	case *ast.IndexListExpr:
		return embeddedName(x.X)
	}
	return ""
}

// Unknown returns, sorted and without repeats, each reference in text that
// names something the API should declare and doesn't: pkg.Name where pkg is
// one of api's package names, and Type.Name where Type is one of its
// types. Other qualifiers (another module's packages, the app's own) are
// not judged. A reference followed by a letter, digit, "_", "*" or "<" is
// a pattern (errors.Err*, errors.Err<Name>) and is skipped, as is one
// preceded by a letter, digit, "_", "." or "/" (part of a longer path).
// Names in ignore (written as in the text, or as "pkg.*" for every name
// of a qualifier, such as an app's generated package that shares a
// package's name) are not reported.
func Unknown(text string, api API, ignore map[string]bool) []string {
	seen := map[string]bool{}
	var out []string
	ident := func(b byte) bool {
		return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
	}
	for i := 0; i < len(text); i++ {
		if text[i] != '.' || i == 0 || i+1 >= len(text) || text[i+1] < 'A' || text[i+1] > 'Z' {
			continue
		}
		s := i
		for s > 0 && ident(text[s-1]) {
			s--
		}
		if s == i || (s > 0 && (text[s-1] == '.' || text[s-1] == '/')) {
			continue
		}
		e := i + 1
		for e < len(text) && ident(text[e]) {
			e++
		}
		if e < len(text) && (text[e] == '*' || text[e] == '<') {
			continue
		}
		q, n := text[s:i], text[i+1:e]
		var known, judged bool
		if q[0] >= 'a' && q[0] <= 'z' {
			names, ok := api.Pkgs[q]
			judged, known = ok, names[n]
		} else {
			members, ok := api.Members[q]
			judged, known = ok, members[n]
		}
		ref := q + "." + n
		if judged && !known && !ignore[ref] && !ignore[q+".*"] && !seen[ref] {
			seen[ref] = true
			out = append(out, ref)
		}
	}
	sort.Strings(out)
	return out
}

func unknownMain(args []string) int {
	skill, dir, ignoreFile := args[0], args[len(args)-1], ""
	switch {
	case len(args) == 2:
	case len(args) == 4 && args[1] == "-ignore":
		ignoreFile = args[2]
	default:
		fmt.Fprintln(os.Stderr, "usage: apisurface -unknown SKILL.md [-ignore FILE] DIR")
		return 2
	}
	text, err := os.ReadFile(skill)
	if err != nil {
		fmt.Fprintln(os.Stderr, "apisurface:", err)
		return 2
	}
	ignore := map[string]bool{}
	if ignoreFile != "" {
		b, err := os.ReadFile(ignoreFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, "apisurface:", err)
			return 2
		}
		for _, l := range strings.Split(string(b), "\n") {
			if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
				ignore[strings.Fields(l)[0]] = true
			}
		}
	}
	api, err := Names(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "apisurface:", err)
		return 2
	}
	bad := Unknown(string(text), api, ignore)
	for _, r := range bad {
		fmt.Println(r)
	}
	if len(bad) > 0 {
		return 1
	}
	return 0
}
