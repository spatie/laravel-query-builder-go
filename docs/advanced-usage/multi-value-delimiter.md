---
title: Multi value delimiter
weight: 4
---

Sometimes values to filter for could include commas. Change the delimiter used to split values in configuration:

```go
querybuilder.New(func(c *querybuilder.Config) {
    c.Delimiter = "|"
})
```

Use `Config(querybuilder.From(r))` on each builder to apply registered settings. Now `filter[voltage]=12,4V|4,7V|2,1V` passes three string values to its filter. This applies to scalar filters, includes, sorts, fields and appends.

Set the delimiter to an empty string to disable splitting for every parameter. To keep only filter values intact globally, set `SplitFilterValues = false`. Other parameters still use the global delimiter.

## Per filter delimiter

```go
query := querybuilder.For(model.Query[Device](), input).
    AllowedFilters(
        querybuilder.Exact[Device]("voltage").Delimiter("|"),
        querybuilder.Exact[Device]("name"),
    )
```

An explicit delimiter overrides global filter splitting, including when `SplitFilterValues` is false. Use `.Delimiter("")` to keep a literal value intact. Filter arrays normalize recursively. Sort and include arrays retain their scalar members without splitting each member again.
