---
title: Extending query builder
weight: 1
---

You can specify a base query instead of a model name, then return to the native builder for any additional methods:

```go
query, err := querybuilder.For(model.Query[User]().Where("id", "=", 42), input).
    IncludeRelations("posts").
    Build(r)
if err != nil {
    return web.Fail(err)
}
user, err := query.Where("active", "=", true).First(r)
if err != nil {
    return web.Fail(err)
}
return web.JSON(user)
```

`For` also accepts a typed `model.Related` query. Your model type, table overrides and native connection selection remain on model reads. No package-owned model is required. Replace the generic type to use another model, including its custom `db` tags and relationship definitions.

Builder methods return values, not mutable references. Assigning a builder creates a branch. Calling `Build` or a read method repeatedly starts from the original subject each time. Captured callback state is shared, so synchronize it if the same builder is used concurrently.

Use `CallbackFilter`, `CustomSort` and `CustomInclude` to inject functions or method values. You may capture your own configurable profile implementation. Callback errors propagate unchanged. Perform fallible lookup work in `CallbackFilter`, where the context and an error return are available. Keep deferred native relationship callbacks free of side effects.
