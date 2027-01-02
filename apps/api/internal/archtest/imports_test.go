// Package archtest checks the import rules that the compiler does not check (ADR 0006).
package archtest

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	modules  = "hris/api/internal/modules/"
	platform = "hris/api/internal/platform/"
)

func TestImportsFollowTheLayers(t *testing.T) {
	var found []string
	checked := 0
	err := filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		checked++
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			target, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if reason := forbidden(filepath.ToSlash(path), target); reason != "" {
				found = append(found, path+" imports "+target+": "+reason)
			}
			if to := wrongDirection(filepath.ToSlash(path), target); to != "" {
				found = append(found, path+" imports the module "+to+" against the direction")
			}
		}
		return nil
	})
	require.NoError(t, err)
	require.Positive(t, checked, "the walk found no file")
	require.Empty(t, found)
}

func forbidden(path, target string) string {
	parts := strings.Split(strings.TrimPrefix(path, "../"), "/")
	name := parts[len(parts)-1]
	switch parts[0] {
	case "platform":
		if parts[1] != "testkit" && (strings.HasPrefix(target, modules) || target == "hris/api/internal/app") {
			return "platform knows no module"
		}
	case "modules":
		if target == "hris/api/internal/app" || target == platform+"testkit" {
			return "a module does not know the app or the test kit"
		}
		// A long file splits into service_<topic>.go and so on (A01), and the part keeps the rules of its layer.
		layer, _, _ := strings.Cut(strings.TrimSuffix(name, ".go"), "_")
		if strings.HasSuffix(target, "/internal/store") && layer != "repository" && layer != "service" && layer != "dto" {
			return "only the repository, the service, and the DTO mapping know the rows"
		}
		if (layer == "service" || layer == "repository") && (target == "net/http" || strings.HasPrefix(target, "github.com/danielgtaylor/huma")) {
			return "a service and a repository know no HTTP"
		}
		if layer == "handlers" && strings.HasPrefix(target, "github.com/jackc/pgx") {
			return "a handler knows no database"
		}
	}
	return ""
}

// allowedModules is the direction of the modules: each one imports only these (ADR 0031). employee stands on top, and auth
// never imports it back: internal/app passes one function.
var allowedModules = map[string][]string{
	"company":      {},
	"location":     {"company"},
	"organization": {"company"},
	"auth":         {"company", "location", "organization"},
	"employee":     {"auth", "company", "location", "organization"},
}

// wrongDirection names the module that the file must not import, or "".
func wrongDirection(path, target string) string {
	file, inModules := strings.CutPrefix(path, "../modules/")
	module, isModule := strings.CutPrefix(target, modules)
	if !inModules || !isModule {
		return ""
	}
	from, _, _ := strings.Cut(file, "/")
	to, _, _ := strings.Cut(module, "/")
	if to == from || slices.Contains(allowedModules[from], to) {
		return ""
	}
	return to
}

func TestTheModulesDependInOneDirection(t *testing.T) {
	require.Equal(t, "employee", wrongDirection("../modules/auth/service.go", modules+"employee"))
	require.Equal(t, "auth", wrongDirection("../modules/organization/service.go", modules+"auth"))
	require.Equal(t, "company", wrongDirection("../modules/new/service.go", modules+"company"), "a new module takes its place in the map first")
	require.Empty(t, wrongDirection("../modules/employee/module.go", modules+"auth"))
	require.Empty(t, wrongDirection("../modules/auth/repository.go", modules+"auth/internal/store"))
	require.Empty(t, wrongDirection("../app/app.go", modules+"employee"))
}

func TestThePlatformAndTheModulesKeepTheirDirection(t *testing.T) {
	require.NotEmpty(t, forbidden("../platform/db/db.go", modules+"auth"))
	require.NotEmpty(t, forbidden("../platform/jobs/jobs.go", "hris/api/internal/app"))
	require.NotEmpty(t, forbidden("../modules/auth/service.go", "hris/api/internal/app"))
	require.NotEmpty(t, forbidden("../modules/auth/service.go", platform+"testkit"))
	require.Empty(t, forbidden("../platform/testkit/app.go", "hris/api/internal/app"))
	require.Empty(t, forbidden("../app/app.go", modules+"auth"))
}

func TestSplitFilesKeepTheRulesOfTheirLayer(t *testing.T) {
	const module, store = "../modules/leave/", modules + "leave/internal/store"
	for path, target := range map[string]string{
		"service_report.go": "net/http", "repository_list.go": "net/http", "handlers_hr.go": "github.com/jackc/pgx/v5", "jobs.go": store,
	} {
		require.NotEmpty(t, forbidden(module+path, target), path)
	}
	for path, target := range map[string]string{"repository_list.go": store, "dto_report.go": store, "handlers_hr.go": "net/http"} {
		require.Empty(t, forbidden(module+path, target), path)
	}
}
