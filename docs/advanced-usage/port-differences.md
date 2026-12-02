---
title: Differences from PHP
weight: 7
---

The PHP implementation is the behavior source. This port also used `spatie/laravel-query-builder-rust` as a reference for allowlist validation, callback boundaries, parsing limits and regression cases. It does not wrap the Rust implementation.

## Native Go extension points

Models are the generic type passed to `For`, not class-name strings. You own their tables, column tags and relationships. Filters, sorts and includes accept your functions or method values. There are no package-owned jobs, persistence models or profile classes to replace. Application profiles can be captured by callbacks.

Go has no dynamically named Eloquent scopes or macros. Register them explicitly. Related property and belongs-to filtering use typed native relationship callbacks or explicitly mapped foreign keys. Callback failures are returned as Go errors. Top-level filter scopes protect existing OR conditions from widening an application's constraints.

## Sparse models and related fields

Laravel Go v0.1.0 deliberately converts `model.Builder.Select` into a row query. Sparse fields therefore use `Select` and a row DTO. Sparse model reads and sparse included models return explicit errors. There are no relation-name casing conversion settings for a path the framework cannot execute.

The native conversion does not transfer a model query's explicit `.On(conn)` connection to the row query. For sparse queries, select the connection using a database-bearing context or call `.On(conn)` on the returned row query. Model reads retain their native explicit connection.

## Includes and aggregates

`IncludeRelations` generates parent paths plus top-level count and exists suffixes. `AllowedIncludes` exposes exactly the names you specify. Aggregate columns and callbacks are explicitly allowlisted. Their values load into model-tagged Go fields, not dynamically named attributes. Constrained counts use native `WithCountQuery`. Other constrained aggregates need application-owned queries because this framework version has no equivalent loader.

## Input and normalization

`FromRequest` reads URL input without consuming bodies. `RequestData` accepts decoded body input explicitly. There is no implicit query/body merge. Malformed URL encoding or brackets return errors, and numeric root keys are rejected. Parsing limits nesting and array indexes. Conflicting parameter shapes are applied in sorted-key order.

Ignored values use Go's type-strict equality, except literal boolean strings also match their booleans. Lists remain lists after ignored values are removed. Null and absent values stay distinct. An empty URL value is an empty string, not a JSON null.

## Soft deletion and releases

The framework does not have PHP's global `SoftDeletes` scope. `Trashed` filters an application-owned deletion timestamp on an otherwise unscoped subject. It cannot remove an existing condition.

The first release is v0.1.0. Later releases advance only the patch number, including for deliberate breaking changes. The documentation alias remains `v1`, independently of Go module versioning.
