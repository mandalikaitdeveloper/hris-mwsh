package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The seed writes invented people with a known password. It is package main, so no program can import it, and
// only it may ask auth for the stored form of that password.
func TestOnlyTheSeedCommandUsesTheSeedLogic(t *testing.T) {
	const method = "HashSeedPassword"
	var callers, packages []string
	err := filepath.WalkDir("../..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		name := strings.TrimPrefix(filepath.ToSlash(path), "../../")
		if strings.HasPrefix(name, "cmd/seed/") && !slices.Contains(packages, file.Name.Name) {
			packages = append(packages, file.Name.Name)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if ok && selector.Sel.Name == method && !slices.Contains(callers, name) {
				callers = append(callers, name)
			}
			return true
		})
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, []string{"main"}, packages)
	require.Equal(t, []string{"cmd/seed/seed.go"}, callers)
}
