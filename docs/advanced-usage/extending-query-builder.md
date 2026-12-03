---
title: Extending query builder
weight: 1
---

You can specify a base query instead of a model name, then return to the native builder for any additional methods:

```go
func activeUser(ctx context.Context, input querybuilder.Request) (User, error) {
	query, err := querybuilder.For(model.Query[User]().Where("id", "=", 42), input).
		IncludeRelations("posts").
		Build(ctx)
	if err != nil {
		return User{}, err
	}
	return query.Where("active", "=", true).First(ctx)
}
```

`For` also accepts a typed `model.Related` query. Your model type, table overrides and native connection selection remain on model reads. No package-owned model is required. Replace the generic type to use another model, including its custom `db` tags and relationship definitions.

Use `CallbackFilter`, `CustomSort` and `CustomInclude` to add your own filtering, sorting and eager loading. These accept functions or method values and return errors to the caller.
