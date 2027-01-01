// SPDX-License-Identifier: GPL-3.0-only

package game

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"strings"
	"testing"

	"gotest.tools/v3/assert"
)

// Check the lookup sites, not every number in a UI layout. Test fixtures can
// intentionally use the original numbers as independent expectations.
func TestNamedAssetReferences(t *testing.T) {
	t.Parallel()

	files := token.NewFileSet()
	check := func(expr ast.Expr) {
		if lit, ok := ast.Unparen(expr).(*ast.BasicLit); ok && lit.Kind == token.INT {
			t.Errorf("%s: raw asset ID %s; use the decoded record or a named assetid constant", files.Position(lit.Pos()), lit.Value)
		}
	}
	err := fs.WalkDir(os.DirFS("."), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}

		for node := range ast.Preorder(file) {
			switch n := node.(type) {
			case *ast.IndexExpr:
				if lookupName(n.X) == "labels" {
					check(n.Index)
				}
			case *ast.CallExpr:
				switch lookupName(n.Fun) {
				case "openImagelist", "openAnimations", "stat":
					if len(n.Args) > 1 {
						check(n.Args[1])
					}
				case "DecodeCell", "addLabel":
					if len(n.Args) > 0 {
						check(n.Args[0])
					}
				}
			case *ast.CompositeLit:
				typ, ok := n.Type.(*ast.SelectorExpr)
				if !ok || lookupName(typ.X) != "bmg" || typ.Sel.Name != "Cell" {
					continue
				}

				for _, field := range n.Elts {
					if pair, ok := field.(*ast.KeyValueExpr); ok {
						field = pair.Value
					}

					check(field)
				}
			}
		}

		return nil
	})
	assert.NilError(t, err)
}

func lookupName(expr ast.Expr) string {
	switch x := expr.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return x.Sel.Name
	}

	return ""
}
