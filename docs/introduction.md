---
title: Introduction
weight: 1
---

This package allows you to filter, sort and include model relationships based on a request. It wraps Laravel Go's native model builder. Your existing query methods remain available before wrapping the subject or after calling `Build`. Query parameter names follow the [JSON API specification](https://jsonapi.org/) as closely as possible.

## Basic usage

The examples use `querybuilder` for `github.com/spatie/laravel-query-builder-go` and `model` for `go.laravel.com/model`. `User` is your own Laravel Go model. In a handler, parse its input once:

```go
input, err := querybuilder.FromRequest(r.Request)
if err != nil {
    return web.Abort(400)
}
```

### Filter a query based on a request

For `/users?filter[name]=John`:

```go
users, err := querybuilder.For(model.Query[User](), input).
    AllowedFilters(querybuilder.Partial[User]("name")).
    Get(r)
if err != nil {
    return web.Fail(err)
}
return web.JSON(users)
```

This fetches all users that contain the string "John" in their name. [Read more about filtering](features/filtering.md).

### Including relationships based on a request

For `/users?include=posts`:

```go
users, err := querybuilder.For(model.Query[User](), input).
    IncludeRelations("posts").
    Get(r)
if err != nil {
    return web.Fail(err)
}
return web.JSON(users)
```

This fetches users with their posts loaded. [Read more about including relationships](features/including-relationships.md).

### Sorting a query based on a request

For `/users?sort=id`:

```go
users, err := querybuilder.For(model.Query[User](), input).
    AllowedSorts(querybuilder.FieldSort[User]("id")).
    Get(r)
if err != nil {
    return web.Fail(err)
}
return web.JSON(users)
```

This sorts users by ascending ID. [Read more about sorting](features/sorting.md).

### Works together with existing queries

```go
subject := model.Query[User]().Where("active", "=", true).Where("score", ">", 42)
query := querybuilder.For(subject, input).
    Config(querybuilder.From(r)).
    IncludeRelations("posts", "permissions")
```

`Config(querybuilder.From(r))` opts into the settings registered with `querybuilder.New()`. Outside a Laravel application, the default settings work with a database-bearing context.

### Selecting fields for a query

For `/users?fields=id,email`:

```go
rows, err := querybuilder.For(model.Query[User](), input).
    AllowedFields("users", "id", "email").
    Select(r)
if err != nil {
    return web.Fail(err)
}
type UserRow struct {
    ID int64 `json:"id"`
    Email string `json:"email"`
}
users, err := rows.Get[UserRow](r)
if err != nil {
    return web.Fail(err)
}
return web.JSON(users)
```

Unlike PHP, sparse selection returns row structs, not partially populated models. [Read more about selecting fields](features/selecting-fields.md).
