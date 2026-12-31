package db_test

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

// The closed list of ADR 0025. A new caller of db.InCompanies is an exception to ADR 0008, so the owner decides it first.
// Each name is "<package>.<function>".
var inCompaniesCallers = []string{
	"auth.AddAccount",                // a new person with several Jabatan
	"auth.GroupAccount",              // the detail of a person in the Group mode
	"auth.SetupSummary",              // the setup summary, at most 100 Companies
	"organization.inSourceAndTarget", // the preview and the copy of a structure
}

func TestOnlyTheFourCallersRunATransactionAcrossCompanies(t *testing.T) {
	files := 0
	err := filepath.WalkDir("../../..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		files++
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		require.Empty(t, foreignCallers(file), path)
		return nil
	})
	require.NoError(t, err)
	require.Greater(t, files, 50, "the walk found the sources")
	require.Len(t, inCompaniesCallers, 4)
}

func TestTheCallerCheckFindsEachWayToNameTheFunction(t *testing.T) {
	for name, test := range map[string]struct {
		source string
		want   []string
	}{
		"a listed caller":       {source: `package auth; func (s *Service) AddAccount() { db.InCompanies() }`},
		"another function":      {source: `package auth; func (s *Service) ListAll() { db.InCompanies() }`, want: []string{"auth.ListAll"}},
		"the name in a module":  {source: `package leave; func AddAccount() { db.InCompanies() }`, want: []string{"leave.AddAccount"}},
		"a value, not a call":   {source: `package leave; func Run() { f := db.InCompanies; f() }`, want: []string{"leave.Run"}},
		"a package variable":    {source: `package leave; var run = db.InCompanies`, want: []string{"leave."}},
		"the other transaction": {source: `package leave; func Run() { db.InCompany() }`},
	} {
		t.Run(name, func(t *testing.T) {
			file, err := parser.ParseFile(token.NewFileSet(), "", test.source, parser.SkipObjectResolution)
			require.NoError(t, err)
			require.Equal(t, test.want, foreignCallers(file))
		})
	}
}

// foreignCallers returns the functions of the file that name InCompanies and are not in the list.
func foreignCallers(file *ast.File) []string {
	var found []string
	for _, declaration := range file.Decls {
		caller := file.Name.Name + "."
		if function, ok := declaration.(*ast.FuncDecl); ok {
			caller += function.Name.Name
		}
		ast.Inspect(declaration, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if ok && selector.Sel.Name == "InCompanies" && !slices.Contains(inCompaniesCallers, caller) {
				found = append(found, caller)
			}
			return true
		})
	}
	return found
}
