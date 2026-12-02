// Package querybuilder applies allowlisted API parameters to Laravel Go queries.
package querybuilder

import (
	"context"

	laravel "go.laravel.com"
)

// Parameters names the request parameters. An empty Filter uses top-level input.
type Parameters struct {
	Filter, Sort, Include, Fields, Append string
}

// Config controls request parsing and unknown-name handling.
type Config struct {
	Parameters                                                      Parameters
	Delimiter                                                       string
	SplitFilterValues                                               bool
	IgnoreUnknownFilters, IgnoreUnknownSorts, IgnoreUnknownIncludes bool
	SnakeCaseFields                                                 bool
	CountSuffix, ExistsSuffix                                       string
}

// DefaultConfig returns PHP-compatible parameter names and strict allowlists.
func DefaultConfig() Config {
	return Config{
		Parameters: Parameters{"filter", "sort", "include", "fields", "append"},
		Delimiter:  ",", SplitFilterValues: true,
		CountSuffix: "Count", ExistsSuffix: "Exists",
	}
}

// Package installs application-scoped request configuration.
type Package struct{ configure []func(*Config) }

// New creates a package. Configuration callbacks run after environment defaults.
func New(configure ...func(*Config)) *Package { return &Package{configure: configure} }

// Register installs fresh configuration on each application build.
func (p *Package) Register(app *laravel.Registrar) error {
	c := DefaultConfig()
	e := app.Env()
	c.Parameters.Filter = e.String("QUERY_BUILDER_FILTER_PARAMETER", c.Parameters.Filter)
	c.Parameters.Sort = e.String("QUERY_BUILDER_SORT_PARAMETER", c.Parameters.Sort)
	c.Parameters.Include = e.String("QUERY_BUILDER_INCLUDE_PARAMETER", c.Parameters.Include)
	c.Parameters.Fields = e.String("QUERY_BUILDER_FIELDS_PARAMETER", c.Parameters.Fields)
	c.Parameters.Append = e.String("QUERY_BUILDER_APPEND_PARAMETER", c.Parameters.Append)
	c.Delimiter = e.String("QUERY_BUILDER_DELIMITER", c.Delimiter)
	c.SplitFilterValues = e.Bool("QUERY_BUILDER_SPLIT_FILTER_VALUES", c.SplitFilterValues)
	c.IgnoreUnknownFilters = e.Bool("QUERY_BUILDER_IGNORE_UNKNOWN_FILTERS", false)
	c.IgnoreUnknownSorts = e.Bool("QUERY_BUILDER_IGNORE_UNKNOWN_SORTS", false)
	c.IgnoreUnknownIncludes = e.Bool("QUERY_BUILDER_IGNORE_UNKNOWN_INCLUDES", false)
	c.SnakeCaseFields = e.Bool("QUERY_BUILDER_SNAKE_CASE_FIELDS", false)
	c.CountSuffix = e.String("QUERY_BUILDER_COUNT_SUFFIX", c.CountSuffix)
	c.ExistsSuffix = e.String("QUERY_BUILDER_EXISTS_SUFFIX", c.ExistsSuffix)
	for _, configure := range p.configure {
		configure(&c)
	}
	app.Services(c)
	return nil
}

// From returns the application's configuration by value.
func From(ctx context.Context) Config { return laravel.ServicesOf[Config](ctx) }

var _ laravel.Package = (*Package)(nil)
