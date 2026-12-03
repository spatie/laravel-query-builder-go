---
title: Filtering
weight: 1
---

## Basic usage

The `filter` query parameter can be used to filter results by one or more properties. Allowed filters must be explicitly specified using `AllowedFilters`.

```go
// GET /users?filter[name]=John&filter[email]=gmail
func filteredUsers(ctx context.Context, input querybuilder.Request) ([]User, error) {
	return querybuilder.For(model.Query[User](), input).
		AllowedFilters(
			querybuilder.Partial[User]("name"),
			querybuilder.Partial[User]("email"),
		).Get(ctx)
}
```

This fetches users whose name contains "John" AND whose email contains "gmail".

## Disallowed filters

Requests for filters not specified in `AllowedFilters` return a `*QueryError`. The error contains the allowed filters.

## Disable InvalidFilterQuery exception

Go returns errors rather than throwing exceptions. Set `Config.IgnoreUnknownFilters = true` to ignore unknown filter names. This does not permit filtering by them. Known filters still apply.

## Partial, beginsWith and endsWith filters

`Partial[User]("name")` matches a substring, ignoring case. `BeginsWith` and `EndsWith` match the beginning or end of a value using your database's case rules. A comma-separated list matches any of its values.

## Exact filters

Use exact filters for IDs and boolean properties:

```go
func exactUsers(ctx context.Context, input querybuilder.Request) ([]User, error) {
	return querybuilder.For(model.Query[User](), input).
		AllowedFilters(querybuilder.Exact[User]("id"), querybuilder.Exact[User]("active")).
		Get(ctx)
}
```

`filter[id]=1,2,3` fetches users with ID 1, 2 or 3. The strings `true` and `false` are converted to booleans, and comma-separated values become a list.

## Operator filters

```go
func usersByScore(ctx context.Context, input querybuilder.Request) ([]User, error) {
	return querybuilder.For(model.Query[User](), input).
		AllowedFilters(querybuilder.Operator[User]("score", "dynamic")).
		Get(ctx)
}
```

`filter[score]=>10,<=20` matches scores greater than 10 and at most 20. You can also specify a fixed operator: `=`, `!=`, `<>`, `<`, `<=`, `>` or `>=`.

## Exact or partial filters for related properties

Related models are statically typed. Instead of discovering a relationship from a dotted filter string, register a typed constraint:

```go
func usersByPost(ctx context.Context, input querybuilder.Request) ([]User, error) {
	filter := querybuilder.RelationFilter[User]("posts.title", "posts",
		func(q *model.Builder[Post], value any) *model.Builder[Post] {
			return q.Where("title", "=", value)
		},
	)
	return querybuilder.For(model.Query[User](), input).AllowedFilters(filter).Get(ctx)
}
```

This uses the native `WhereHas` relationship constraint. For list input, handle `[]any` in the callback, for example with `WhereIn`.

## BelongsTo filters

Filter a model's foreign key directly with `Exact[Post]("author", "user_id")`, or use `RelationFilter[Post, User]` with a native constraint on the related key. Explicit mapping supports custom column names and typed relationships without guessing foreign keys.

## Scope filters

Go scopes are functions, not dynamically named model methods. Register a `CallbackFilter` that calls your scope with the normalized value. Use its context to resolve model arguments with `model.Find` or `model.FromRoute` in the handler. Return lookup errors instead of dropping the filter.

## Trashed filters

Laravel Go v0.1.0 does not install PHP's `SoftDeletes` global scope. For your own nullable deletion timestamp:

```go
func trashedUsers(ctx context.Context, input querybuilder.Request) ([]User, error) {
	return querybuilder.For(model.Query[User](), input).
		AllowedFilters(querybuilder.Trashed[User]("trashed", "deleted_at")).
		Get(ctx)
}
```

`with` leaves the subject unchanged. `only` adds `IS NOT NULL`. Other values, and an absent parameter, add `IS NULL`. Start from an unscoped subject because a callback cannot remove a deletion constraint you already added.

## Callback filters

```go
func popularUsers(ctx context.Context, input querybuilder.Request) ([]User, error) {
	popular := querybuilder.CallbackFilter("popular",
		func(ctx context.Context, q *model.Builder[User], value any, column string) (*model.Builder[User], error) {
			return q.Where(column, ">", value), nil
		}, "score",
	)
	return querybuilder.For(model.Query[User](), input).AllowedFilters(popular).Get(ctx)
}
```

Callbacks receive the current query, value and column name. Return any error to the caller.

## Custom filters

Use an application's function or a method value as `FilterFunc[User]`. It may capture your own profile, repository or configuration. No package-specific subclass or service-container replacement is required. Custom sorts and includes expose the same native model builder.

## Filter aliases

```go
func nameFilter() querybuilder.Filter[User] {
	return querybuilder.Exact[User]("public_name", "name")
}
```

Only `public_name` is accepted in requests. The database column name remains private unless you allow it separately.

## Ignored filters values

```go
func nameFilter() querybuilder.Filter[User] {
	return querybuilder.Exact[User]("name").Ignore("all", "unknown")
}
```

The filter ignores the supplied values. If every requested value is ignored, the filter is not applied.

## Default Filter Values

```go
func activeFilter() querybuilder.Filter[User] {
	return querybuilder.Exact[User]("active").Default(true)
}
```

The default applies when the filter is not present in the request. Use `UnsetDefault()` to remove it.

## Nullable Filter

```go
func deletedAtFilter() querybuilder.Filter[User] {
	return querybuilder.Exact[User]("deleted_at").Nullable()
}
```

`Nullable` passes nil input through to the callback. An exact nil matches SQL NULL. `Default(nil)` also enables nullable filtering. URL `filter[name]=` is an empty string, not nil. Use `RequestData` for explicit JSON null or a custom callback for application-specific empty-value rules.

## Filter groups (OR / AND conjunction)

### Basic usage

```go
func searchFilter() querybuilder.Filter[User] {
	return querybuilder.GroupOr("search",
		querybuilder.Partial[User]("name"),
		querybuilder.Partial[User]("email"),
	)
}
```

`filter[search]=john` searches either member, enclosed in parentheses. The group's public name is the only request parameter exposed by this declaration.

### `groupAnd`

Use `GroupAnd` to require every member to match the same input.

### Multiple independent groups

Register several named groups in `AllowedFilters`. Each group stays parenthesized and combines with other top-level filters using AND.

### Combining with top-level filters

Application constraints and ordinary top-level filters remain outside the group. A search OR cannot bypass a tenant or active-user constraint.

### Mixed member types

Groups accept exact, partial, operator, relationship and callback filters.

### Validation

Groups must contain at least one filter. Set defaults on the group, not on its members.
