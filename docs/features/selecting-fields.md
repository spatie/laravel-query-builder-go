---
title: Selecting fields
weight: 4
---

Sometimes you'll want to fetch only a couple fields to reduce the overall size of your SQL query. Specify allowed fields with `AllowedFields` and request them with the `fields` query parameter.

## Basic usage

The following example fetches only users' ID and name:

```go
// GET /users?fields[users]=id,name
rows, err := querybuilder.For(model.Query[User](), input).
    AllowedFields("users", "id", "name").
    Select(r)
if err != nil {
    return web.Fail(err)
}
type UserRow struct {
    ID int64 `json:"id"`
    Name string `json:"name"`
}
users, err := rows.Get[UserRow](r)
if err != nil {
    return web.Fail(err)
}
return web.JSON(users)
```

The first `AllowedFields` argument identifies the root request table key. Allowed columns can be unqualified or prefixed with that key. Unqualified requests such as `fields=id,name` use the same allowlist. `SnakeCaseFields` converts requested `firstName` to `first_name` before checking it.

With no requested fields, `Select` selects every root column. An allowlist controls which fields the client can request, not which fields your endpoint always returns. Use a response DTO or model JSON tags to hide sensitive data.

Laravel Go's `model.Builder.Select` changes the query type to `*db.Query`. Consequently sparse reads return row DTOs rather than hydrated models. `Get`, `First`, `Count`, `Paginate` and `Build` return `ErrModelFields` when sparse fields are requested. They never silently ignore a field selection.

For an explicit database connection, bind the execution context with `conn.Context(r)` and call `rows.On(conn)` when needed. The native `model.Builder.Select` does not transfer a model builder's `.On(conn)` setting to its returned `*db.Query`. Use model reads when you need native model connection and relationship behavior without this conversion.

## Disallowed fields/selects

Selecting a field outside `AllowedFields` returns a `*QueryError` with `Kind == "fields"`. No request value becomes raw SQL. Unrecognized root field names fail before extension callbacks run.

Unsupported nested values are skipped while valid siblings retain their table mapping. URL arrays accept scalar values. For explicit body input, pass decoded maps and arrays to `RequestData`.

## Selecting fields for included relations

Laravel Go v0.1.0 cannot hydrate models or eager-loaded relationships from partial column projections. Related `fields[posts]` input returns `ErrRelatedFields`. `Select` with requested includes returns `ErrSelectIncludes` rather than dropping the includes. Native loads already present on the subject are not carried into row reads either.

Return complete models through `Get`, then map their loaded relationships into response DTOs when you only need a subset of JSON attributes. This reduces response size but does not reduce selected SQL columns. PHP's relation-name casing and relation table-name conversion settings do not apply to this unsupported sparse-relationship path.
