// Package enums finds a package's enumerations: the defined string types
// that have constants, in the package and in the packages it imports from
// its own module.
package enums

import (
	"go/constant"
	"go/types"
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
	return s
}

// AddLocal adds constants declared inside functions of the package being
// checked, which a package's scope does not list.
func (s *Set) AddLocal(c *types.Const) { s.add(c) }

func (s *Set) add(c *types.Const) {
	named, ok := c.Type().(*types.Named)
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
	name := c.Pkg().Name() + "." + c.Name()
	for _, have := range s.Values[v] {
		if have == name {
			return
		}
	}
	s.Values[v] = append(s.Values[v], name)
}

// IsEnum reports whether t is one of the set's enumeration types.
func (s *Set) IsEnum(t types.Type) bool {
	named, ok := t.(*types.Named)
	return ok && s.Types[named.Obj()]
}

// IsString reports whether t's underlying type is string.
func IsString(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&types.IsString != 0
}

// ModulePrefix returns the first three elements of an import path, the
// usual module root of a hosted module.
func ModulePrefix(path string) string {
	parts := strings.SplitN(path, "/", 4)
	if len(parts) > 3 {
		parts = parts[:3]
	}
	return strings.Join(parts, "/")
}

// InModule reports whether path is prefix or below it.
func InModule(path, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}
