// Package app wires the platform and every module. It is the only package that knows all modules (A06).
package app

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"sync"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"hris/api/internal/modules/auth"
	"hris/api/internal/modules/company"
	"hris/api/internal/modules/employee"
	"hris/api/internal/modules/location"
	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/filestore"
	"hris/api/internal/platform/geocode"
	"hris/api/internal/platform/geozone"
	"hris/api/internal/platform/httpserver"
	"hris/api/internal/platform/imports"
	"hris/api/internal/platform/jobs"
	"hris/api/internal/platform/ratelimit"
	"hris/api/internal/platform/report"
	"hris/api/internal/platform/sealed"
)

// Deps is what the outside gives to the app. A test passes fakes for external systems only (T04).
type Deps struct {
	Pool            *pgxpool.Pool
	Redis           *redis.Client
	WebServerSecret string

	// Sealed, RecoveryCodeKey, and RateLimitKey come from the environment (Config).
	Sealed          *sealed.Box
	RecoveryCodeKey []byte
	RateLimitKey    []byte

	// FileStorage is nil when the deployment has none (Config).
	FileStorage filestore.Storage
	// Geocoder holds the settings of the address search. Without them the search is off (ADR 0029).
	Geocoder geocode.Config
}

// App holds the wired API.
type App struct {
	Handler http.Handler
	API     huma.API
	Probe   *httpserver.Probe
	// Routes are the route groups. New registers every module in them.
	Routes actor.Routes

	auths     *auth.Service     // cmd/worker runs its jobs
	locations *location.Service // and the imports
	files     *filestore.Files
	imports   *imports.Store
}

// keepUploadsInMemory stops net/http from writing a part of a form to a temporary file. Huma parses the form on a
// copy of the request, so nothing removes that file, and an upload must not stay on the disk (S28). Every body is
// at most httpserver.MaxBodyBytes, so no part reaches the limit. Huma reads a package variable, so the value is set
// once for the process, also when tests build many apps at once.
var keepUploadsInMemory = sync.OnceFunc(func() { humago.MultipartMaxMemory = httpserver.MaxBodyBytes })

// New builds the services in the order of their dependencies and registers their operations. It opens no connection
// and reads no table, because cmd/openapi calls it without any dependency.
func New(deps Deps) (*App, error) {
	// Before the first registration: Huma computes the validation texts and the error schema then.
	apierror.Install()

	mux := http.NewServeMux()
	probe := httpserver.AddHealth(mux, map[string]httpserver.Check{
		"postgres": func(ctx context.Context) error { return deps.Pool.Ping(ctx) },
		"redis":    func(ctx context.Context) error { return deps.Redis.Ping(ctx).Err() },
	})
	keepUploadsInMemory()
	api := humago.New(mux, humaConfig())

	// The order follows the dependencies (A06).
	limiter := ratelimit.New(deps.Redis, deps.RateLimitKey)
	// The API only inserts jobs (J01).
	inserter, err := jobs.NewInserter(deps.Pool)
	if err != nil {
		return nil, err
	}
	reports := report.NewMaker(deps.Pool, limiter)
	files := filestore.New(filestore.Deps{Pool: deps.Pool, Storage: deps.FileStorage, Jobs: inserter})
	companies := company.New(company.Deps{Pool: deps.Pool, Limiter: limiter, Files: files, Reports: reports})
	organizations := organization.New(organization.Deps{
		Pool: deps.Pool, Companies: companies, Limiter: limiter, HolderNames: auth.HolderNames,
	})
	// The border data of the zones is loaded once for the process.
	zones, err := geozone.NewFinder()
	if err != nil {
		return nil, err
	}
	// A wrong setting of the search stops the start (S21).
	geocoder, err := geocode.New(deps.Geocoder, limiter)
	if err != nil {
		return nil, err
	}
	locations := location.New(location.Deps{
		Pool: deps.Pool, Companies: companies, Zones: zones, Geocoder: geocoder, Limiter: limiter,
		Jobs: inserter, Organizations: organizations, AccountActive: auth.AccountActive,
	})
	auths := auth.New(auth.Deps{
		Pool: deps.Pool, Companies: companies, Employees: employee.New(), Organization: organizations, Locations: locations,
		Sealed: deps.Sealed, RecoveryCodeKey: deps.RecoveryCodeKey, Limiter: limiter,
		Reports: reports,
	})

	routes := actor.NewRoutes(api, auths.Authenticate)
	company.Register(routes, companies)
	organization.Register(routes, organizations)
	location.Register(routes, locations)
	auth.Register(routes, auths)

	return &App{
		Handler:   httpserver.ClientAddress(deps.WebServerSecret, httpserver.Wrap(mux)),
		API:       api,
		Probe:     probe,
		Routes:    routes,
		auths:     auths,
		locations: locations,
		files:     files,
		imports:   imports.New(deps.Pool),
	}, nil
}

func humaConfig() huma.Config {
	config := huma.DefaultConfig("HRIS API", "1")
	// No documentation or schema route is served (S24). cmd/openapi writes the contract.
	config.OpenAPIPath, config.DocsPath, config.SchemasPath = "", "", ""
	config.CreateHooks = nil // the default hook adds a $schema field to every answer
	config.RejectUnknownQueryParameters = true
	config.Transformers = []huma.Transformer{apierror.AddRequestID}
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"bearer": {Type: "http", Scheme: "bearer", Description: "Opaque session token (ADR 0010)"},
	}
	return config
}

// NewLogger makes the process logger. JSON escapes control characters in every value (S26).
func NewLogger(config Config) *slog.Logger {
	if config.LogJSON {
		return slog.New(slog.NewJSONHandler(os.Stdout, nil))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, nil))
}
