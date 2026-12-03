# Build Laravel Go model queries from API requests

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-query-builder-go?style=flat-square)](https://github.com/spatie/laravel-query-builder-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-query-builder-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-query-builder-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-query-builder-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-query-builder-go)

Filter, sort and include relationships based on an API request. Start from a native Laravel Go model query to keep your application constraints, custom model types and relationship loading.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-query-builder-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-query-builder-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-query-builder-go@v0.1.0
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    "github.com/spatie/laravel-query-builder-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{ querybuilder.New() },
    }
}
```

## Usage

```go
// GET /users?filter[name]=John&sort=-score&include=posts
input, err := querybuilder.FromRequest(r.Request)
if err != nil {
    return web.Abort(400)
}

users, err := querybuilder.For(model.Query[User]().Where("active", "=", true), input).
    Config(querybuilder.From(r)).
    AllowedFilters(querybuilder.Partial[User]("name")).
    AllowedSorts(querybuilder.FieldSort[User]("score")).
    IncludeRelations("posts").
    Get(r)
if err != nil {
    return web.Fail(err)
}
return web.JSON(users)
```

`User` is your application's model type. Import `go.laravel.com/model` and `go.laravel.com/web` in the handler. Unknown names return a `*querybuilder.QueryError` with HTTP status 400, before any filter, sort or include callback runs.

Authorize the request in your handler or policy before executing the query. Filter allowlists do not provide authorization. Keep tenant or visibility constraints on the base builder passed to `For`. Package registration installs configuration only, without routes, middleware or migrations.

Use `Exact`, `Partial`, `BeginsWith`, `EndsWith`, `Operator`, `GroupOr`, `GroupAnd` and `Trashed` for built-in filters. `CallbackFilter`, `CustomSort` and `CustomInclude` expose the native builder for customization. `RelationFilter` uses typed relationship constraints. Includes support nested relationships, count, exists, min, max, sum and avg.

Sparse fields use `AllowedFields(...).Select(r)` and a row DTO. Laravel Go v0.1.0 does not support sparse hydrated models or sparse eager-loaded relationships. These requests return explicit errors instead of silently selecting extra data. See [selecting fields](docs/features/selecting-fields.md) and [port differences](docs/advanced-usage/port-differences.md).

See the [documentation](https://spatie.be/docs/laravel-query-builder-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [Alex Vanderbist](https://github.com/AlexVanderbist)
- [Original package contributors](https://github.com/spatie/laravel-query-builder/graphs/contributors)
- [All Contributors](https://github.com/spatie/laravel-query-builder-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
