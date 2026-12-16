# Changelog

## v0.1.1

- Require Laravel Go v0.4.0, which renamed the relationship callbacks `RelationFilter` uses (`WhereHas` is now `HasWhere`). Applications on Laravel Go v0.3.0 or earlier keep using v0.1.0. Custom includes must call `WithWhere` and `WithCountWhere` instead of `WithQuery` and `WithCountQuery`. Thanks to Mohamed Elkmeshi (@MElkmeshi).

## v0.1.0

- Port request filters, sorts, relationship includes, aggregates and sparse row selection to Laravel Go.
- Add generic model customization, callback extensions and application-scoped configuration.
- Add SQLite host-route tests, parser fuzzing and PHP-shaped documentation.
- Document framework differences for sparse models, relationship constraints and soft deletion.
