---
title: Installation and setup
weight: 2
---

You can install the package with Go:

```sh
go get github.com/spatie/laravel-query-builder-go@v0.1.0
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

Installing the Go module alone does not activate the package. No config publishing or Composer discovery is needed. Registration uses Laravel's native registrar. It is safe to reuse one package across isolated applications.

Registration only installs configuration. It adds no migrations, middleware, commands, jobs, listeners or scheduled work. Your application owns the routes, authorization, models and relationships. Includes use native eager loading, not lazy loading.

## Configuration

Start from `DefaultConfig()` outside an application. In a handler, use the app's settings explicitly:

```go
query := querybuilder.For(model.Query[User](), input).Config(querybuilder.From(r))
```

Callbacks passed to `New` run after environment values. Invalid boolean environment values stop application startup. Settings belong to the application, not process-global variables.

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

`FromRequest` reads only query input. For a decoded JSON body, use `RequestData(map[string]any{...})` explicitly. Query parameters are not implicitly merged with body input. Duplicate scalar keys keep the last value. When conflicting bracket shapes are supplied, keys are applied in sorted order. Nesting is limited to 32 components and indexes to 10,000.
