// Package enums finds a package's enumerations: the defined string types
// that have constants, in the package and in the packages it imports from
// its own module.
package enums

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// Set is the enumerations a package can see.
type Set struct {
	// Types holds every enumeration type, by its object.
	Types map[*types.TypeName]bool
	// Values maps a declared value to the constants that hold it, written
	// as package.Name.
	Values map[string][]string
}

// Of collects the enumerations of pkg and of the packages it imports,
// directly or not, whose path starts with the same module prefix: the
// first three elements of pkg's path (github.com/org/repo), or the whole
// path when it has fewer.
func Of(pkg *types.Package) *Set {
	s := &Set{Types: map[*types.TypeName]bool{}, Values: map[string][]string{}}
	prefix := ModulePrefix(pkg.Path())
	seen := map[*types.Package]bool{}
	var walk func(p *types.Package)
	walk = func(p *types.Package) {
		if seen[p] || !InModule(p.Path(), prefix) {
			return
		}
		seen[p] = true
		scope := p.Scope()
		for _, name := range scope.Names() {
			if c, ok := scope.Lookup(name).(*types.Const); ok {
				s.add(c)
			}
		}
		for _, dep := range p.Imports() {
			walk(dep)
		}
	}
	walk(pkg)
	for v, holders := range Known {
		for _, h := range holders {
			s.addValue(v, h)
		}
	}
	return s
}

// Known holds values declared by packages a checked package may not
// import, by value, as package.Name. neozp-lint fills it from every
// package of a run with AddKnown before the checks start, so a value
// declared anywhere in the module is known everywhere; under go vet it
// stays empty and a package sees only what it imports.
var Known = map[string][]string{}

// AddKnown adds the string constants of p's scope, those of a defined
// string type, to Known.
func AddKnown(p *types.Package) {
	scope := p.Scope()
	for _, name := range scope.Names() {
		c, ok := scope.Lookup(name).(*types.Const)
		if !ok {
			continue
		}
		named, ok := types.Unalias(c.Type()).(*types.Named)
		if !ok || !IsString(named) || c.Val().Kind() != constant.String {
			continue
		}
		v := constant.StringVal(c.Val())
		if v == "" {
			continue
		}
		h := c.Pkg().Name() + "." + c.Name()
		if !slices.Contains(Known[v], h) {
			Known[v] = append(Known[v], h)
		}
	}
}

// AddLocal adds constants declared inside functions of the package being
// checked, which a package's scope does not list.
func (s *Set) AddLocal(c *types.Const) { s.add(c) }

func (s *Set) add(c *types.Const) {
	named, ok := types.Unalias(c.Type()).(*types.Named)
	if !ok || !IsString(named) {
		return
	}
	s.Types[named.Obj()] = true
	if c.Val().Kind() != constant.String {
		return
	}
	v := constant.StringVal(c.Val())
	if v == "" {
		return
	}
	s.addValue(v, c.Pkg().Name()+"."+c.Name())
}

func (s *Set) addValue(v, name string) {
	if !slices.Contains(s.Values[v], name) {
		s.Values[v] = append(s.Values[v], name)
	}
}

// IsEnum reports whether t is one of the set's enumeration types.
func (s *Set) IsEnum(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	return ok && s.Types[named.Obj()]
}

// IsString reports whether t's underlying type is string.
func IsString(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&types.IsString != 0
}

// ModulePrefix returns the first three elements of an import path, the
// usual module root of a hosted module. The tests outside a package, whose
// path ends in _test, are of its module.
func ModulePrefix(path string) string {
	parts := strings.SplitN(strings.TrimSuffix(path, "_test"), "/", 4)
	if len(parts) > 3 {
		parts = parts[:3]
	}
	return strings.Join(parts, "/")
}

// InModule reports whether path is prefix or below it, or the tests outside
// prefix's own package.
func InModule(path, prefix string) bool {
	path = strings.TrimSuffix(path, "_test")
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

// IsTestHelper reports whether p is a package that helps tests, named with
// the "test" ending the standard library uses (httptest, iotest).
func IsTestHelper(p *types.Package) bool { return strings.HasSuffix(p.Name(), "test") }

// Tests makes the checks read tests, and nothing else. neozp-lint sets it for
// a run with -tests; under go vet it stays false.
var Tests = false

// Skip reports whether no check looks at f: a generated file, or a test,
// which go vet hands to an analyzer with the package it tests. With Tests it
// is the other way round, and code that is no test is skipped.
func Skip(fset *token.FileSet, f *ast.File) bool {
	return ast.IsGenerated(f) || strings.HasSuffix(fset.Position(f.FileStart).Filename, "_test.go") != Tests
}
