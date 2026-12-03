---
title: Introduction
weight: 1
---

This package allows you to filter, sort and include model relationships based on a request. It uses Laravel Go's native model builder, so you can start from an existing query and continue using native methods after calling `Build`. Query parameter names follow the [JSON API specification](https://jsonapi.org/) as closely as possible.

## Basic usage

The examples import `context`, `go.laravel.com/model` and `github.com/spatie/laravel-query-builder-go`. `User` is your application's model. Parse the HTTP request with `querybuilder.FromRequest(request)` and pass the result as `input`.

### Filter a query based on a request: `/users?filter[name]=John`:

```go
func filteredUsers(ctx context.Context, input querybuilder.Request) ([]User, error) {
	return querybuilder.For(model.Query[User](), input).
		AllowedFilters(querybuilder.Partial[User]("name")).
		Get(ctx)
}
```

This fetches all users that contain the string "John" in their name. [Read more about filtering](features/filtering.md).

### Including relations based on a request: `/users?include=posts`:

```go
func usersWithPosts(ctx context.Context, input querybuilder.Request) ([]User, error) {
	return querybuilder.For(model.Query[User](), input).
		IncludeRelations("posts").
		Get(ctx)
}
```

This fetches users with their posts loaded. [Read more about including relationships](features/including-relationships.md).

### Sorting a query based on a request: `/users?sort=id`:

```go
func sortedUsers(ctx context.Context, input querybuilder.Request) ([]User, error) {
	return querybuilder.For(model.Query[User](), input).
		AllowedSorts(querybuilder.FieldSort[User]("id")).
		Get(ctx)
}
```

This sorts users by ascending ID. [Read more about sorting](features/sorting.md).

### Works together nicely with existing queries:

```go
func activeUsers(ctx context.Context, input querybuilder.Request) ([]User, error) {
	subject := model.Query[User]().Where("active", "=", true).Where("score", ">", 42)
	return querybuilder.For(subject, input).
		Config(querybuilder.From(ctx)).
		IncludeRelations("posts", "permissions").
		Get(ctx)
}
```

`Config(querybuilder.From(ctx))` applies the settings registered with `querybuilder.New()`.

### Selecting fields for a query: `/users?fields=id,email`

```go
type UserRow struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

func selectedUsers(ctx context.Context, input querybuilder.Request) ([]UserRow, error) {
	rows, err := querybuilder.For(model.Query[User](), input).
		AllowedFields("users", "id", "email").
		Select(ctx)
	if err != nil {
		return nil, err
	}
	return rows.Get[UserRow](ctx)
}
```

Unlike PHP, sparse selection returns row structs, not partially populated models. [Read more about selecting fields](features/selecting-fields.md).
