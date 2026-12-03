---
title: Sorting
weight: 2
---

## Basic usage

The `sort` query parameter determines which property to sort by. Allowed sorts must be explicitly specified with `AllowedSorts`.

```go
// GET /users?sort=name,-score
func sortedUsers(ctx context.Context, input querybuilder.Request) ([]User, error) {
	return querybuilder.For(model.Query[User](), input).
		AllowedSorts(querybuilder.FieldSort[User]("name"), querybuilder.FieldSort[User]("score")).
		Get(ctx)
}
```

Sorts are ascending by default. A `-` prefix requests descending order. The example sorts users by name, then by score in descending order.

For a default sort, call `DefaultSorts(querybuilder.FieldSort[User]("-score"))`. Defaults apply only when the request contains no sorts. A default does not expose its name to request input. Register it separately with `AllowedSorts` when clients should also be able to request it.

## Disallowed sorts

Requesting a sort that has not been allowed returns a `*QueryError`. Set `IgnoreUnknownSorts` in the config to ignore unknown names.

## Custom sorts

Use a function or method value for a custom sort:

```go
func nameLength() querybuilder.Sort[User] {
	return querybuilder.CustomSort("name-length",
		func(q *model.Builder[User], descending bool) (*model.Builder[User], error) {
			if descending {
				return q.OrderByRaw("LENGTH(name) DESC"), nil
			}
			return q.OrderByRaw("LENGTH(name) ASC"), nil
		},
	)
}
```

The callback receives the query and whether descending order was requested.

## Using an alias for sorting

```go
func nameSort() querybuilder.Sort[User] {
	return querybuilder.FieldSort[User]("public_name", "name")
}
```

Clients request `sort=public_name` or `sort=-public_name`. The internal column is never inferred from client input.
