---
title: Including relationships
weight: 3
---

## Basic usage

The `include` query parameter loads relationships with the resulting models. Relationships must be explicitly allowed.

```go
// GET /users?include=posts,permissions
func usersWithRelations(ctx context.Context, input querybuilder.Request) ([]User, error) {
	return querybuilder.For(model.Query[User](), input).
		IncludeRelations("posts", "permissions").
		Get(ctx)
}
```

Define relationships using Laravel Go's model struct tags. `IncludeRelations` allows each given relationship, its parent paths, and the top-level `Count` and `Exists` convenience names. To expose only one exact name, use `AllowedIncludes(Relationship[User]("posts"))` instead.

## Default includes

Use `DefaultIncludes("posts")` after allowing the relationship, or start from a native subject with `.With("posts")`. Native subject loads always remain active. `DefaultIncludes` applies only when no nonempty include list is supplied.

## Disallowed includes

Requesting relationships that have not been allowed returns a `*QueryError`. Set `Config.IgnoreUnknownIncludes` to ignore these names instead.

## Nested relationships

```go
func usersWithComments(ctx context.Context, input querybuilder.Request) ([]User, error) {
	return querybuilder.For(model.Query[User](), input).
		IncludeRelations("posts.comments").Get(ctx)
}
```

This permits both `include=posts.comments` and `include=posts`. For polymorphic `morph_to` parents, register a `CustomInclude` using typed native `WithQuery` calls instead of a dotted path beyond the polymorphic segment.

## Including related model count

`IncludeRelations("posts")` also permits `include=postsCount`. Your model needs a count field:

```go
type User struct {
	ID         int64  `json:"id"`
	Posts      []Post `json:"posts,omitzero" model:"has_many"`
	PostsCount *int   `json:"posts_count,omitzero" model:"count"`
}
```

Use `Count[User]("numberOfPosts", "posts")` for an explicit alias. Declare the aggregate field on your model before loading it.

## Including related model exists

`include=postsExists` loads a native existence aggregate. Declare a field such as `HasPosts *bool` tagged `model:"exists=posts"`. An explicit alias uses `Exists[User]("hasArticles", "posts")`.

## Including aggregate values (min, max, sum, avg)

```go
func usersWithVotes(ctx context.Context, input querybuilder.Request) ([]User, error) {
	return querybuilder.For(model.Query[User](), input).
		AllowedIncludes(querybuilder.Aggregate[User]("postsVotesSum", "sum", "posts", "votes")).
		Get(ctx)
}
```

Use `"min"`, `"max"`, `"sum"` or `"avg"` as the function. Declare the matching model field, for example `PostsVotes *int` tagged `model:"sum=posts.votes"`. The JSON name belongs to your model's `json` tag. Request aliases do not dynamically add fields to Go structs.

Pointer fields distinguish unloaded or absent values from loaded zero values.

## Constraining aggregate includes

Use `CustomInclude` and native `WithCountQuery` for constrained counts:

```go
func approvedCount() querybuilder.Include[User] {
	return querybuilder.CustomInclude("approvedPostsCount",
		func(q *model.Builder[User]) (*model.Builder[User], error) {
			return q.WithCountQuery("posts", func(posts *model.Builder[Post]) *model.Builder[Post] {
				return posts.Where("approved", "=", true)
			}), nil
		},
	)
}
```

Laravel Go v0.1.0 does not expose constrained min, max, sum, avg or exists loaders. For these, use a custom query in your application.

## Include aliases

`Relationship[User]("articles", "posts")` allows `include=articles` while loading the native `posts` relationship. The returned JSON key remains the model's `json` tag. This alias does not automatically expose `articlesCount` or `articlesExists`. Register those explicitly when needed.

## Custom includes

Use a function or method value with `CustomInclude` to load additional relationships or change the query.

## Callback includes

```go
func recentPosts() querybuilder.Include[User] {
	return querybuilder.CustomInclude("recentPosts",
		func(q *model.Builder[User]) (*model.Builder[User], error) {
			return q.WithQuery("posts", func(posts *model.Builder[Post]) *model.Builder[Post] {
				return posts.Latest("id").Limit(3)
			}), nil
		},
	)
}
```

Native limits apply per parent. Callback errors propagate unchanged.

## Selecting included fields

Laravel Go v0.1.0 does not support sparse eager-loaded models. A related `fields[...]` request returns `ErrRelatedFields`. Use application response DTOs to control serialized attributes. See [selecting fields](selecting-fields.md).

## Include casing

Include names match exactly. Choose your public spelling independently from the native relationship name using an alias. `IncludeRelations` uses the exact paths you provide. `CountSuffix` and `ExistsSuffix` control generated convenience names.

## Eloquent API resources

Go does not use Eloquent API resource classes. Return your model or map it into an application-owned response DTO. Unloaded relationship fields can use `json:"posts,omitzero"`. Avoid returning sensitive columns merely because they were needed by a query.
