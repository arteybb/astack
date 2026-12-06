package arch

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
)

// nestWhy lists the statement kinds .astack.json may forbid nesting for.
var nestWhy = map[string]string{
	"for":    "for inside for; move the inner loop into its own function",
	"switch": "switch inside switch; move the inner switch into its own function",
}

func nestKind(n ast.Node) string {
	switch n.(type) {
	case *ast.ForStmt, *ast.RangeStmt:
		return "for"
	case *ast.SwitchStmt, *ast.TypeSwitchStmt:
		return "switch"
	}
	return ""
}

func checkNesting(dir string, files []string, kinds map[string]bool) []Violation {
	fset := token.NewFileSet()
	var vs []Violation
	for _, f := range files {
		file, err := parser.ParseFile(fset, filepath.Join(dir, filepath.FromSlash(f)), nil, parser.SkipObjectResolution)
		// A file that does not parse is reported by the build in make check.
		if err != nil {
			continue
		}
		for _, n := range nested(file, kinds) {
			vs = append(vs, Violation{Path: fmt.Sprintf("%s:%d", f, fset.Position(n.Pos()).Line), Why: nestWhy[nestKind(n)]})
		}
	}
	return vs
}

// nested returns every statement of a forbidden kind that sits inside another
// statement of the same kind in the same function. A function literal starts a
// new function, so a loop in a closure inside a loop is not nested.
func nested(root ast.Node, kinds map[string]bool) []ast.Node {
	var found []ast.Node
	var walk func(n ast.Node, open map[string]bool)
	walk = func(n ast.Node, open map[string]bool) {
		ast.Inspect(n, func(c ast.Node) bool {
			if c == n {
				return true
			}
			if lit, ok := c.(*ast.FuncLit); ok {
				walk(lit.Body, nil)
				return false
			}
			kind := nestKind(c)
			if !kinds[kind] {
				return true
			}
			if open[kind] {
				found = append(found, c)
			}
			walk(c, with(open, kind))
			return false
		})
	}
	walk(root, nil)
	return found
}

func with(open map[string]bool, kind string) map[string]bool {
	next := map[string]bool{kind: true}
	for k := range open {
		next[k] = true
	}
	return next
}
