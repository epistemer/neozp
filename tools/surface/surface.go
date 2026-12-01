// Package main measures how much of each neozp module's exported surface an
// app uses (neozp decision D2: a package reaches v1 when the app uses its
// whole surface with no open bug or contradiction; the progress report of
// 2026-11-29, §5.2, found nothing measured that).
//
// It loads the app with its tests, records every exported package-level
// identifier of a neozp module (functions, types, constants, variables, and
// the declared methods of exported types) that the app's code refers to,
// and compares that with every exported identifier of every package in the
// module versions the app's go.mod selects. Identifiers used only in
// *_test.go files are reported apart from the rest.
//
// What it does not count: struct fields, interface methods (an interface is
// used when its type is), and a method that only satisfies an interface.
// Generated files of the app (zz_*.go, *_templ.go) count as the app's code.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// Options say what to measure.
type Options struct {
	// AppDir is the app's module root.
	AppDir string
	// Prefix selects the modules to measure: every module in the app's
	// build list whose path starts with it.
	Prefix string
	// Self is the app's own module path, never measured.
	Self string
	// Catalogues are import paths of packages that are a data set, not an
	// API: ui/icons has one function per icon. They are counted apart, so
	// 2,500 unused icons don't read as 2,500 unused features.
	Catalogues []string
}

// Module is a measured module.
type Module struct {
	Path    string
	Version string
	Dir     string
}

// Ident is one exported identifier.
type Ident struct {
	Pkg  string // import path
	File string // file name, relative to the module
	Type string // the receiver type of a method, else ""
	Name string
	Kind string // func, method, type, const, var
}

// Key identifies an identifier the same way in every load.
func (i Ident) Key() string {
	if i.Type != "" {
		return i.Pkg + "." + i.Type + "." + i.Name
	}
	return i.Pkg + "." + i.Name
}

// Use is how the app refers to an identifier.
type Use int

const (
	Unused Use = iota
	TestsOnly
	Code
)

// Package is the result for one import path.
type Package struct {
	Path    string
	Module  string
	Imports bool // the app's own packages import it
	// Catalogue marks a data set counted apart (Options.Catalogues).
	Catalogue bool
	Idents    []Ident
	Use       map[string]Use
}

// Result is the whole measurement.
type Result struct {
	Modules  []Module
	Packages []*Package
}

// Analyze measures the app in o.AppDir.
func Analyze(o Options) (*Result, error) {
	mods, err := buildList(o)
	if err != nil {
		return nil, err
	}
	used, imported, err := appUses(o, mods)
	if err != nil {
		return nil, err
	}
	res := &Result{Modules: mods}
	for _, m := range mods {
		pkgs, err := modulePackages(o, m)
		if err != nil {
			return nil, err
		}
		res.Packages = append(res.Packages, pkgs...)
	}
	for _, p := range res.Packages {
		p.Imports = imported[p.Path]
		for _, c := range o.Catalogues {
			if c == p.Path {
				p.Catalogue = true
			}
		}
		p.Use = map[string]Use{}
		for _, id := range p.Idents {
			p.Use[id.Key()] = used[id.Key()]
		}
	}
	// A package of test helpers (uitest, i18ntest, ...) the app never imports
	// is not part of the surface being measured.
	kept := res.Packages[:0]
	for _, p := range res.Packages {
		if isTestHelper(p.Path) && !p.Imports {
			continue
		}
		kept = append(kept, p)
	}
	res.Packages = kept
	sort.Slice(res.Packages, func(i, j int) bool { return res.Packages[i].Path < res.Packages[j].Path })
	return res, nil
}

func isTestHelper(path string) bool {
	last := path[strings.LastIndex(path, "/")+1:]
	return strings.HasSuffix(last, "test")
}

// skipDir reports whether an import path is outside a module's surface:
// internal packages, commands, examples, spikes, test data and tools.
func skipPath(modPath, path string) bool {
	rel := strings.TrimPrefix(strings.TrimPrefix(path, modPath), "/")
	for _, seg := range strings.Split(rel, "/") {
		switch seg {
		case "internal", "cmd", "examples", "spikes", "testdata", "tools", "dev", "vendor":
			return true
		}
	}
	return false
}

func buildList(o Options) ([]Module, error) {
	cmd := exec.Command("go", "list", "-m", "-json", "all")
	cmd.Dir = o.AppDir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list -m: %v\n%s", err, stderr.String())
	}
	var mods []Module
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var m struct {
			Path, Version, Dir string
			Main               bool
			Replace            *struct{ Path, Dir string }
		}
		if err := dec.Decode(&m); err != nil {
			return nil, err
		}
		if m.Main || m.Path == o.Self || !strings.HasPrefix(m.Path, o.Prefix) {
			continue
		}
		dir := m.Dir
		if m.Replace != nil && m.Replace.Dir != "" {
			dir = m.Replace.Dir
		}
		if dir == "" {
			continue // in the graph, not in the build: no sources on disk
		}
		mods = append(mods, Module{Path: m.Path, Version: m.Version, Dir: dir})
	}
	sort.Slice(mods, func(i, j int) bool { return mods[i].Path < mods[j].Path })
	return mods, nil
}

const loadMode = packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
	packages.NeedImports | packages.NeedTypes | packages.NeedSyntax | packages.NeedTypesInfo

// appUses loads the app with its tests and returns how it refers to the
// measured modules' identifiers, and which measured packages its own
// packages import.
func appUses(o Options, mods []Module) (map[string]Use, map[string]bool, error) {
	fset := token.NewFileSet()
	cfg := &packages.Config{Mode: loadMode, Dir: o.AppDir, Tests: true, Fset: fset}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		return nil, nil, err
	}
	root, _ := filepath.Abs(o.AppDir)
	measured := func(path string) bool {
		for _, m := range mods {
			if path == m.Path || strings.HasPrefix(path, m.Path+"/") {
				return true
			}
		}
		return false
	}
	used := map[string]Use{}
	imported := map[string]bool{}
	for _, p := range pkgs {
		if p.TypesInfo == nil {
			continue
		}
		for path := range p.Imports {
			if measured(path) {
				imported[path] = true
			}
		}
		for id, obj := range p.TypesInfo.Uses {
			key, ok := objectKey(obj)
			if !ok || !measured(obj.Pkg().Path()) {
				continue
			}
			file := fset.Position(id.Pos()).Filename
			if !strings.HasPrefix(file, root+string(filepath.Separator)) {
				continue // generated test main and the like
			}
			u := Code
			if strings.HasSuffix(file, "_test.go") {
				u = TestsOnly
			}
			if u > used[key] {
				used[key] = u
			}
		}
	}
	return used, imported, nil
}

// objectKey names a package-level identifier or a declared method.
func objectKey(obj types.Object) (string, bool) {
	if obj == nil || obj.Pkg() == nil || !obj.Exported() {
		return "", false
	}
	switch o := obj.(type) {
	case *types.Func:
		o = o.Origin()
		sig := o.Type().(*types.Signature)
		if r := sig.Recv(); r != nil {
			name := recvName(r.Type())
			if name == "" {
				return "", false // an interface's method
			}
			return o.Pkg().Path() + "." + name + "." + o.Name(), true
		}
		if o.Parent() != o.Pkg().Scope() {
			return "", false
		}
		return o.Pkg().Path() + "." + o.Name(), true
	case *types.TypeName, *types.Const, *types.Var:
		if v, ok := obj.(*types.Var); ok && v.IsField() {
			return "", false
		}
		if obj.Parent() != obj.Pkg().Scope() {
			return "", false
		}
		return obj.Pkg().Path() + "." + obj.Name(), true
	}
	return "", false
}

// recvName is the name of a method's receiver type, "" for an interface.
func recvName(t types.Type) string {
	for {
		switch x := t.(type) {
		case *types.Pointer:
			t = x.Elem()
			continue
		case *types.Alias:
			t = types.Unalias(x)
			continue
		case *types.Named:
			if _, ok := x.Underlying().(*types.Interface); ok {
				return ""
			}
			return x.Obj().Name()
		}
		return ""
	}
}

// modulePackages lists the exported identifiers of every package of a module.
func modulePackages(o Options, m Module) ([]*Package, error) {
	fset := token.NewFileSet()
	cfg := &packages.Config{Mode: loadMode &^ packages.NeedTypesInfo, Dir: o.AppDir, Fset: fset}
	pkgs, err := packages.Load(cfg, m.Path+"/...")
	if err != nil {
		return nil, err
	}
	var out []*Package
	for _, p := range pkgs {
		if p.Types == nil || p.Name == "main" || skipPath(m.Path, p.PkgPath) {
			continue
		}
		// A nested module's packages belong to that module.
		if !inModule(m, p, fset) {
			continue
		}
		pkg := &Package{Path: p.PkgPath, Module: m.Path + "@" + m.Version}
		scope := p.Types.Scope()
		for _, name := range scope.Names() {
			obj := scope.Lookup(name)
			if !obj.Exported() {
				continue
			}
			file := relFile(m, fset.Position(obj.Pos()).Filename)
			if generated(file) {
				continue
			}
			switch o := obj.(type) {
			case *types.Func:
				pkg.Idents = append(pkg.Idents, Ident{Pkg: p.PkgPath, File: file, Name: name, Kind: "func"})
			case *types.Const:
				pkg.Idents = append(pkg.Idents, Ident{Pkg: p.PkgPath, File: file, Name: name, Kind: "const"})
			case *types.Var:
				pkg.Idents = append(pkg.Idents, Ident{Pkg: p.PkgPath, File: file, Name: name, Kind: "var"})
			case *types.TypeName:
				pkg.Idents = append(pkg.Idents, Ident{Pkg: p.PkgPath, File: file, Name: name, Kind: "type"})
				named, ok := types.Unalias(o.Type()).(*types.Named)
				if !ok || o.IsAlias() || named.Obj().Pkg() != p.Types {
					continue
				}
				if _, isIface := named.Underlying().(*types.Interface); isIface {
					continue
				}
				for i := 0; i < named.NumMethods(); i++ {
					f := named.Method(i)
					if !f.Exported() {
						continue
					}
					mf := relFile(m, fset.Position(f.Pos()).Filename)
					if generated(mf) {
						continue
					}
					pkg.Idents = append(pkg.Idents, Ident{Pkg: p.PkgPath, File: mf, Type: name, Name: f.Name(), Kind: "method"})
				}
			}
		}
		if len(pkg.Idents) == 0 {
			continue
		}
		sort.Slice(pkg.Idents, func(i, j int) bool {
			a, b := pkg.Idents[i], pkg.Idents[j]
			if a.File != b.File {
				return a.File < b.File
			}
			if a.Type != b.Type {
				return a.Type < b.Type
			}
			return a.Name < b.Name
		})
		out = append(out, pkg)
	}
	return out, nil
}

// inModule says whether a package's files live in the module's directory and
// not under a nested module's go.mod.
func inModule(m Module, p *packages.Package, fset *token.FileSet) bool {
	if len(p.GoFiles) == 0 {
		return false
	}
	dir := filepath.Dir(p.GoFiles[0])
	for d := dir; strings.HasPrefix(d, m.Dir); d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			return d == m.Dir
		}
		if d == m.Dir {
			break
		}
	}
	return false
}

func relFile(m Module, file string) string {
	if r, err := filepath.Rel(m.Dir, file); err == nil && !strings.HasPrefix(r, "..") {
		return filepath.ToSlash(r)
	}
	return filepath.ToSlash(file)
}

func generated(file string) bool {
	base := file[strings.LastIndex(file, "/")+1:]
	return strings.HasPrefix(base, "zz_") || strings.HasSuffix(base, "_templ.go")
}
