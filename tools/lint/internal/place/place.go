// Package place says whether what holds a literal belongs to another module,
// whose API asks for a string: its own types, and the arguments of its
// functions.
package place

import (
	"go/ast"
	"go/types"

	"github.com/epistemer/neozp/tools/lint/internal/enums"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Outside reports whether t, or what it points to, is a named type declared
// outside the module.
func Outside(t types.Type, prefix string) bool {
	if t == nil {
		return false
	}
	n, ok := Elem(t).(*types.Named)
	return ok && (n.Obj().Pkg() == nil || !enums.InModule(n.Obj().Pkg().Path(), prefix))
}

// Elem is t without its alias, and what it points to if it is a pointer. In
// []*T{{...}} the inner literal's type is *T.
func Elem(t types.Type) types.Type {
	t = types.Unalias(t)
	if p, ok := t.(*types.Pointer); ok {
		t = types.Unalias(p.Elem())
	}
	return t
}

// Unnamed reports whether t has no name of its own, as []string and
// map[string]string: what is made of it says nothing about whose it is.
func Unnamed(t types.Type) bool {
	switch types.Unalias(t).(type) {
	case *types.Slice, *types.Array, *types.Map, *types.Basic:
		return true
	}
	return false
}

// Held reports whether what stands in the composite literal cl is another
// module's to name: cl is of its type, or cl's type has no name and cl is
// given to that module. stack holds the nodes around cl.
func Held(pass *analysis.Pass, prefix string, cl *ast.CompositeLit, stack []ast.Node) bool {
	t := pass.TypesInfo.TypeOf(cl)
	return Outside(t, prefix) || t != nil && Unnamed(t) && Given(pass, prefix, cl, stack)
}

// Given reports whether e, a value of a type with no name, is given to
// another module: as an argument whose parameter says what it takes, or as
// part of a value of that module's type. An argument of any, or of a type
// parameter (slices.Contains), is still the module's own value, and so is a
// row given to encoding/csv: the columns of its file are the app's to name.
func Given(pass *analysis.Pass, prefix string, e ast.Expr, stack []ast.Node) bool {
	for i := len(stack) - 1; i >= 0; i-- {
		switch p := stack[i].(type) {
		case *ast.ParenExpr:
			e = p
		case *ast.KeyValueExpr:
		case *ast.CompositeLit:
			t := pass.TypesInfo.TypeOf(p)
			if t == nil || !Unnamed(t) {
				return Outside(t, prefix)
			}
			e = p
		case *ast.AssignStmt:
			return Assigned(pass, prefix, p, e)
		case *ast.CallExpr:
			if tv := pass.TypesInfo.Types[p.Fun]; tv.IsType() {
				if !Unnamed(tv.Type) {
					return Outside(tv.Type, prefix)
				}
				e = p
				continue
			}
			fn, ok := typeutil.Callee(pass.TypesInfo, p).(*types.Func)
			if !ok || fn.Pkg() != nil && (enums.InModule(fn.Pkg().Path(), prefix) || fn.Pkg().Path() == "encoding/csv") {
				return false
			}
			t := param(fn, p, e)
			return t != nil && !types.IsInterface(t)
		default:
			return false
		}
	}
	return false
}

// param is the declared type of the parameter that takes the argument e. A
// type parameter's own type counts as an interface.
func param(fn *types.Func, call *ast.CallExpr, e ast.Expr) types.Type {
	ps := fn.Origin().Signature().Params()
	for i, a := range call.Args {
		if a != e || ps.Len() == 0 {
			continue
		}
		t := ps.At(min(i, ps.Len()-1)).Type()
		if fn.Signature().Variadic() && i >= ps.Len()-1 && !call.Ellipsis.IsValid() {
			t = t.(*types.Slice).Elem()
		}
		if s, ok := t.Underlying().(*types.Slice); ok && types.IsInterface(s.Elem()) {
			return s.Elem()
		}
		return t
	}
	return nil
}

// Generic reports whether the parameter of fn that takes e is of a type
// parameter: slices.Contains(names, "tools") compares a value of the
// module's own.
func Generic(fn *types.Func, call *ast.CallExpr, e ast.Expr) bool {
	t := param(fn, call, e)
	if s, ok := t.(*types.Slice); ok {
		t = s.Elem()
	}
	_, ok := t.(*types.TypeParam)
	return ok
}

// Assigned reports whether as sets e in a field, or under a key, of a type of
// another module's.
func Assigned(pass *analysis.Pass, prefix string, as *ast.AssignStmt, e ast.Expr) bool {
	if len(as.Lhs) != len(as.Rhs) {
		return false
	}
	for i, r := range as.Rhs {
		if r != e {
			continue
		}
		switch l := ast.Unparen(as.Lhs[i]).(type) {
		case *ast.SelectorExpr:
			v, ok := pass.TypesInfo.Uses[l.Sel].(*types.Var)
			return ok && (v.Pkg() == nil || !enums.InModule(v.Pkg().Path(), prefix))
		case *ast.IndexExpr:
			return Outside(pass.TypesInfo.TypeOf(l.X), prefix)
		}
	}
	return false
}
