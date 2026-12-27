---
title: Installation and setup
weight: 4
---

## Upgrading to v0.1.3

Upgrade Laravel Go to v0.7.0 with this package. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred table and resource parameter names, custom commands and jobs, and decimal comparisons before deploying. Relationship filters with limits or offsets now apply those bounds to each parent's related rows.

You can install the package with Go:

```sh
go get github.com/spatie/laravel-query-builder-go@v0.1.3
```

Add the package to your application's `bootstrap/app.go`:

```go
import (
	"github.com/spatie/laravel-query-builder-go"
	laravel "go.laravel.com"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{
			querybuilder.New(func(c *querybuilder.Config) {
				c.Delimiter = "|"
			}),
		},
	}
}
```

Registering the package makes its configuration available to your application. There are no migrations to run.

## Configuration

Start from `DefaultConfig()` outside an application. In a handler, use the app's settings explicitly:

```go
func users(ctx context.Context, input querybuilder.Request) ([]User, error) {
	return querybuilder.For(model.Query[User](), input).
		Config(querybuilder.From(ctx)).Get(ctx)
}
```

You can change the settings in the callback passed to `New` or use the following environment variables:

| Setting | Environment variable | Default |
| --- | --- | --- |
| `Parameters.Filter` | `QUERY_BUILDER_FILTER_PARAMETER` | `filter` |
| `Parameters.Sort` | `QUERY_BUILDER_SORT_PARAMETER` | `sort` |
| `Parameters.Include` | `QUERY_BUILDER_INCLUDE_PARAMETER` | `include` |
| `Parameters.Fields` | `QUERY_BUILDER_FIELDS_PARAMETER` | `fields` |
| `Parameters.Append` | `QUERY_BUILDER_APPEND_PARAMETER` | `append` |
| `Delimiter` | `QUERY_BUILDER_DELIMITER` | `,` |
| `SplitFilterValues` | `QUERY_BUILDER_SPLIT_FILTER_VALUES` | `true` |
| `IgnoreUnknownFilters` | `QUERY_BUILDER_IGNORE_UNKNOWN_FILTERS` | `false` |
| `IgnoreUnknownSorts` | `QUERY_BUILDER_IGNORE_UNKNOWN_SORTS` | `false` |
| `IgnoreUnknownIncludes` | `QUERY_BUILDER_IGNORE_UNKNOWN_INCLUDES` | `false` |
| `SnakeCaseFields` | `QUERY_BUILDER_SNAKE_CASE_FIELDS` | `false` |
| `CountSuffix` | `QUERY_BUILDER_COUNT_SUFFIX` | `Count` |
| `ExistsSuffix` | `QUERY_BUILDER_EXISTS_SUFFIX` | `Exists` |

Set `Parameters.Filter` to an empty string for top-level filters. Every top-level parameter then participates in the filter allowlist. Set a suffix to empty to disable its generated convenience includes. Explicit include names and callbacks remain available.

`FromRequest` reads query input. To use a decoded JSON body instead, pass it to `RequestData`.
