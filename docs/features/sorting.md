---
title: Sorting
weight: 2
---

## Basic usage

The `sort` query parameter determines which property to sort by. Allowed sorts must be explicitly specified with `AllowedSorts`.

```go
// GET /users?sort=name,-score
users, err := querybuilder.For(model.Query[User](), input).
    AllowedSorts(querybuilder.FieldSort[User]("name"), querybuilder.FieldSort[User]("score")).
    Get(r)
if err != nil {
    return web.Fail(err)
}
return web.JSON(users)
```

Sorts are ascending by default. A `-` prefix requests descending order. Multiple sorts apply in request order. Existing ordering on the subject remains before request ordering, matching PHP's append behavior. Start with an unordered subject when clients should choose the primary sort.

For a default sort, call `DefaultSorts(querybuilder.FieldSort[User]("-score"))`. Defaults apply only when the request contains no sorts. A default does not expose its name to request input. Register it separately with `AllowedSorts` when clients should also be able to request it.

## Disallowed sorts

Unknown sort names return a `*QueryError` with `Kind == "sorts"`. Set `IgnoreUnknownSorts` in the config to ignore unknown names. Unknown input never becomes a database identifier. An ignored unknown request sort still suppresses defaults, as it is an explicit request.

## Custom sorts

Use a function or method value for a custom sort:

```go
length := querybuilder.CustomSort("name-length",
    func(q *model.Builder[User], descending bool) (*model.Builder[User], error) {
        if descending {
            return q.OrderByRaw("LENGTH(name) DESC"), nil
        }
        return q.OrderByRaw("LENGTH(name) ASC"), nil
    },
)
```

Only the allowlisted public name comes from the request. Raw SQL expressions must be application-owned. Errors from custom sorts propagate unchanged. A leading minus on `CustomSort` sets its direction when used as a default. An explicit request chooses its own direction.

## Using an alias for sorting

```go
querybuilder.FieldSort[User]("public_name", "name")
```

Clients request `sort=public_name` or `sort=-public_name`. The internal column is never inferred from client input.
