---
title: Differences from PHP
weight: 7
---

Most request conventions work the same way as the PHP package. The following differences matter when moving an endpoint to Go.

## Native Go extension points

Pass your typed model query to `For`. Use functions with `CallbackFilter`, `CustomSort` and `CustomInclude` in place of PHP classes, scopes and macros. Related-property filters use typed relationship callbacks or explicitly mapped foreign keys.

## Sparse models and related fields

Use `Select` and row structs for sparse fields. Laravel Go v0.1.0 cannot hydrate partially selected models or relationships. See [selecting fields](../features/selecting-fields.md), including how to retain an explicitly selected database connection.

## Includes and aggregates

Declare relationship and aggregate fields on your Go models. Count and exists convenience includes are available through `IncludeRelations`. Other aggregate columns must be allowed explicitly. Constrained counts use native `WithCountQuery`. Other constrained aggregates need application queries.

## Request input

`FromRequest` reads URL input. To use decoded body input instead, pass it to `RequestData`. An empty URL value is an empty string, not JSON null.

## Soft deletion

Laravel Go v0.1.0 has no global `SoftDeletes` scope. `Trashed` filters your application's nullable deletion timestamp. Start from an unscoped query, as the filter cannot remove an existing condition.
