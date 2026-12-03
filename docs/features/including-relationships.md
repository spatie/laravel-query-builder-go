---
title: Including relationships
weight: 3
---

## Basic usage

The `include` query parameter loads relationships with the resulting models. Relationships must be explicitly allowed.

```go
// GET /users?include=posts,permissions
users, err := querybuilder.For(model.Query[User](), input).
    IncludeRelations("posts", "permissions").
    Get(r)
if err != nil {
    return web.Fail(err)
}
return web.JSON(users)
```

Define relationships using Laravel Go's model struct tags. `IncludeRelations` allows each given relationship, its parent paths, and the top-level `Count` and `Exists` convenience names. To expose only one exact name, use `AllowedIncludes(Relationship[User]("posts"))` instead.

## Default includes

Use `DefaultIncludes("posts")` after allowing the relationship, or start from a native subject with `.With("posts")`. Native subject loads always remain active. `DefaultIncludes` applies only when no nonempty include list is supplied.

## Disallowed includes

Unknown names return a `*QueryError` with `Kind == "includes"`. Setting `Config.IgnoreUnknownIncludes` ignores unknown names without invoking any callback for them. Application-owned defaults must also be allowlisted.

## Nested relationships

```go
query := querybuilder.For(model.Query[User](), input).
    IncludeRelations("posts.comments")
```

This permits both `include=posts.comments` and `include=posts`. For polymorphic `morph_to` parents, register a `CustomInclude` using typed native `WithQuery` calls instead of a dotted path beyond the polymorphic segment.

## Including related model count

`IncludeRelations("posts")` also permits `include=postsCount`. Your model needs a count field:

```go
type User struct {
    ID int64 `json:"id"`
    Posts []Post `json:"posts,omitzero" model:"has_many"`
    PostsCount *int `json:"posts_count,omitzero" model:"count"`
}
```

Use `Count[User]("numberOfPosts", "posts")` for an explicit alias. Aggregate fields must exist on the model. Bad application declarations panic according to the native builder's contract, rather than waiting for a client to supply an arbitrary column name.

## Including related model exists

`include=postsExists` loads a native existence aggregate. Declare a field such as `HasPosts *bool` tagged `model:"exists=posts"`. An explicit alias uses `Exists[User]("hasArticles", "posts")`.

## Including aggregate values (min, max, sum, avg)

```go
query := querybuilder.For(model.Query[User](), input).
    AllowedIncludes(querybuilder.Aggregate[User]("postsVotesSum", "sum", "posts", "votes"))
```

Use `"min"`, `"max"`, `"sum"` or `"avg"` as the function. Declare the matching model field, for example `PostsVotes *int` tagged `model:"sum=posts.votes"`. The JSON name belongs to your model's `json` tag. Request aliases do not dynamically add fields to Go structs.

Unlike count and exists convenience includes, aggregate column names are always explicit. Clients cannot choose the relationship, function or column. Pointer fields distinguish unloaded or absent values from loaded zero values.

## Constraining aggregate includes

Use `CustomInclude` and native `WithCountQuery` for constrained counts:

```go
approved := querybuilder.CustomInclude("approvedPostsCount",
    func(q *model.Builder[User]) (*model.Builder[User], error) {
        return q.WithCountQuery("posts", func(posts *model.Builder[Post]) *model.Builder[Post] {
            return posts.Where("approved", "=", true)
        }), nil
    },
)
```

Laravel Go v0.1.0 does not expose constrained min, max, sum, avg or exists loaders. For these, use a custom query or response calculation in application code. Do not assume `WithCountQuery` changes the other aggregates.

## Include aliases

`Relationship[User]("articles", "posts")` allows `include=articles` while loading the native `posts` relationship. The returned JSON key remains the model's `json` tag. This alias does not automatically expose `articlesCount` or `articlesExists`. Register those explicitly when needed.

## Custom includes

Use a function or method value with `CustomInclude`. It can capture an application-owned profile and return a replacement native query. This is the extension point for custom eager-load behavior, not a second service registration.

## Callback includes

```go
recent := querybuilder.CustomInclude("recentPosts",
    func(q *model.Builder[User]) (*model.Builder[User], error) {
        return q.WithQuery("posts", func(posts *model.Builder[Post]) *model.Builder[Post] {
            return posts.Latest("id").Limit(3)
        }), nil
    },
)
```

Native limits apply per parent. Callback errors propagate unchanged.

## Selecting included fields

Laravel Go v0.1.0 does not support sparse eager-loaded models. A related `fields[...]` request returns `ErrRelatedFields`. Use application response DTOs to control serialized attributes. See [selecting fields](selecting-fields.md).

## Include casing

Include names match exactly. Choose your public spelling independently from the native relationship name using an alias. `IncludeRelations` uses the exact paths you provide. `CountSuffix` and `ExistsSuffix` control generated convenience names.

## Eloquent API resources

Go does not use Eloquent API resource classes. Return your model or map it into an application-owned response DTO. Unloaded relationship fields can use `json:"posts,omitzero"`. Avoid returning sensitive columns merely because they were needed by a query.
