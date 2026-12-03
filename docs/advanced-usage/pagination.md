---
title: Pagination
weight: 2
---

This package uses Laravel Go's native paginator. In a handler, `r.Page(15)` reads the page number and selects a page size of 15:

```go
func usersPage(r *web.Request, input querybuilder.Request) (*pagination.Paginator[User], error) {
	users, err := querybuilder.For(model.Query[User](), input).
		AllowedFilters(querybuilder.Partial[User]("name")).
		DefaultSorts(querybuilder.FieldSort[User]("id")).
		Paginate(r, r.Page(15))
	if err != nil {
		return nil, err
	}
	return users.WithQueryString(), nil
}
```

Always use a deterministic order, including a unique tie-breaker. For simple or cursor pagination, call `Build(r)` and then the native `SimplePaginate` or `CursorPaginate` method. Sparse row queries returned by `Select` can use the native typed row paginators.

## Adding Parameters to Pagination

By default request parameters are not added to pagination links. `WithQueryString()` retains them. Use `Appends(url.Values{...})` to retain only chosen parameters. These return new paginator values, so return the value they produce.
