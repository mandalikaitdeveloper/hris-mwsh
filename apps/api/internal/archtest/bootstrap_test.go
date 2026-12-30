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

// BR29: the API has no operation for the first holder of the system role. So only cmd/bootstrap names the method
// outside the file that declares it.
func TestOnlyTheBootstrapCommandGivesTheFirstSystemRole(t *testing.T) {
	const method = "GiveFirstSystemRole"
	var callers []string
	err := filepath.WalkDir("../..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			name := strings.TrimPrefix(filepath.ToSlash(path), "../../")
			if ok && selector.Sel.Name == method && !slices.Contains(callers, name) {
				callers = append(callers, name)
			}
			return true
		})
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, []string{"cmd/bootstrap/main.go"}, callers)
}
