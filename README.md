# Build Laravel Go model queries from API requests

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-query-builder-go?style=flat-square)](https://github.com/spatie/laravel-query-builder-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-query-builder-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-query-builder-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-query-builder-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-query-builder-go)

This package allows you to filter, sort and include model relationships based on a request. Query parameter names follow the [JSON API specification](https://jsonapi.org/) as closely as possible.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-query-builder-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-query-builder-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.4.0` or newer.

```sh
go get github.com/spatie/laravel-query-builder-go@v0.1.1
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
	"github.com/spatie/laravel-query-builder-go"
	laravel "go.laravel.com"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{querybuilder.New()},
	}
}
```

## Usage

```go
// GET /users?filter[name]=John&sort=-score&include=posts
func users(ctx context.Context, request *http.Request) ([]User, error) {
	input, err := querybuilder.FromRequest(request)
	if err != nil {
		return nil, err
	}
	return querybuilder.For(model.Query[User](), input).
		Config(querybuilder.From(ctx)).
		AllowedFilters(querybuilder.Partial[User]("name")).
		AllowedSorts(querybuilder.FieldSort[User]("score")).
		IncludeRelations("posts").
		Get(ctx)
}
```

`User` is your application's model type. Import `context`, `net/http`, `go.laravel.com/model` and this package.

You can start from an existing model query, use [custom filters](docs/features/filtering.md), [include relationships](docs/features/including-relationships.md) and [sort the results](docs/features/sorting.md).

To fetch only selected columns, use `AllowedFields` and `Select`. Go returns row structs rather than partially populated models. See [selecting fields](docs/features/selecting-fields.md).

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
