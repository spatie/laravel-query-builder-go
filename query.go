package querybuilder

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
)

// QueryError reports names outside an allowlist. It renders as HTTP 400.
type QueryError struct {
	Kind             string
	Unknown, Allowed []string
}

func (e *QueryError) Error() string {
	return fmt.Sprintf("querybuilder: %s %v not allowed, allowed: %v", e.Kind, e.Unknown, e.Allowed)
}
func (e *QueryError) StatusCode() int { return 400 }

// ValueError reports an invalid built-in filter value.
type ValueError struct {
	Name  string
	Value any
}

func (e *ValueError) Error() string {
	return fmt.Sprintf("querybuilder: invalid value for filter %q", e.Name)
}
func (e *ValueError) StatusCode() int { return 400 }

// ErrModelFields means sparse fields require Select and a row DTO, not model reads.
var ErrModelFields = errors.New("querybuilder: sparse fields require Select and a row DTO, Laravel Go model reads select all columns")

// ErrRelatedFields means Laravel Go cannot project fields of eager-loaded models.
var ErrRelatedFields = errors.New("querybuilder: sparse fields on included models are not supported by Laravel Go")

// ErrSelectIncludes prevents silently losing eager loads when converting to a row query.
var ErrSelectIncludes = errors.New("querybuilder: Select cannot return included models, use model reads and a response DTO")

// Sort maps a public name to a native sort. A leading minus sets its default direction.
type Sort[T any] struct {
	name       string
	descending bool
	apply      func(*model.Builder[T], bool) (*model.Builder[T], error)
}

// FieldSort orders by a trusted column. Requests select only the public name.
func FieldSort[T any](name string, column ...string) Sort[T] {
	internal := strings.TrimLeft(name, "-")
	if len(column) > 0 {
		internal = column[0]
	}
	return CustomSort(name, func(q *model.Builder[T], descending bool) (*model.Builder[T], error) {
		if descending {
			return q.OrderByDesc(internal), nil
		}
		return q.OrderBy(internal), nil
	})
}

// CustomSort registers custom ordering, including multiple columns or expressions.
func CustomSort[T any](name string, apply func(*model.Builder[T], bool) (*model.Builder[T], error)) Sort[T] {
	return Sort[T]{strings.TrimLeft(name, "-"), strings.HasPrefix(name, "-"), apply}
}

// Include maps a public name to typed relationship or aggregate loading.
type Include[T any] struct {
	name  string
	apply func(*model.Builder[T]) (*model.Builder[T], error)
}

// CustomInclude registers a relationship, constrained load or aggregate callback.
func CustomInclude[T any](name string, apply func(*model.Builder[T]) (*model.Builder[T], error)) Include[T] {
	return Include[T]{name, apply}
}

// Relationship eager-loads a trusted relationship path, optionally under an alias.
func Relationship[T any](name string, relation ...string) Include[T] {
	path := name
	if len(relation) > 0 {
		path = relation[0]
	}
	return CustomInclude(name, func(q *model.Builder[T]) (*model.Builder[T], error) { return q.With(path), nil })
}

// Count includes the related model count in the model's count-tagged field.
func Count[T any](name, relation string) Include[T] {
	return CustomInclude(name, func(q *model.Builder[T]) (*model.Builder[T], error) { return q.WithCount(relation), nil })
}

// Exists includes related model existence in its exists-tagged field.
func Exists[T any](name, relation string) Include[T] {
	return CustomInclude(name, func(q *model.Builder[T]) (*model.Builder[T], error) { return q.WithExists(relation), nil })
}

// Aggregate includes min, max, sum or avg in the corresponding model-tagged field.
func Aggregate[T any](name, function, relation, column string) Include[T] {
	return CustomInclude(name, func(q *model.Builder[T]) (*model.Builder[T], error) {
		switch function {
		case "min":
			return q.WithMin(relation, column), nil
		case "max":
			return q.WithMax(relation, column), nil
		case "sum":
			return q.WithSum(relation, column), nil
		case "avg":
			return q.WithAvg(relation, column), nil
		default:
			return nil, fmt.Errorf("querybuilder: invalid aggregate %q", function)
		}
	})
}

// Builder keeps an immutable native subject and request configuration. Methods
// return copies. Callbacks must synchronize their own shared mutable captures.
type Builder[T any] struct {
	subject             *model.Builder[T]
	request             Request
	config              Config
	filters             []Filter[T]
	sorts, defaultSorts []Sort[T]
	includes            []Include[T]
	defaultIncludes     []string
	fields              []string
	fieldTable          string
}

// For wraps an existing model or model.Related query, preserving its constraints.
func For[T any](subject *model.Builder[T], request Request) Builder[T] {
	return Builder[T]{subject: subject, request: request, config: DefaultConfig()}
}

// Config replaces parsing settings. Use From(r) for registered app settings.
func (b Builder[T]) Config(c Config) Builder[T] { b.config = c; return b }

// AllowedFilters replaces the allowlist. Independent filters combine with AND.
func (b Builder[T]) AllowedFilters(filters ...Filter[T]) Builder[T] {
	b.filters = slices.Clone(filters)
	return b
}

// AllowedSorts replaces the request sort allowlist.
func (b Builder[T]) AllowedSorts(sorts ...Sort[T]) Builder[T] {
	b.sorts = slices.Clone(sorts)
	return b
}

// DefaultSorts sets trusted defaults, without exposing them to request input.
func (b Builder[T]) DefaultSorts(sorts ...Sort[T]) Builder[T] {
	b.defaultSorts = slices.Clone(sorts)
	return b
}

// AllowedIncludes registers explicit includes. Nested names match exactly.
func (b Builder[T]) AllowedIncludes(includes ...Include[T]) Builder[T] {
	b.includes = slices.Clone(includes)
	return b
}

// IncludeRelations adds PHP-style parent paths and top-level Count/Exists names.
func (b Builder[T]) IncludeRelations(relations ...string) Builder[T] {
	b.includes = slices.Clone(b.includes)
	for _, relation := range relations {
		if b.config.CountSuffix != "" && strings.HasSuffix(relation, b.config.CountSuffix) {
			b.includes = append(b.includes, Count[T](relation, strings.TrimSuffix(relation, b.config.CountSuffix)))
			continue
		}
		if b.config.ExistsSuffix != "" && strings.HasSuffix(relation, b.config.ExistsSuffix) {
			b.includes = append(b.includes, Exists[T](relation, strings.TrimSuffix(relation, b.config.ExistsSuffix)))
			continue
		}
		parts := strings.Split(relation, ".")
		for i := range parts {
			path := strings.Join(parts[:i+1], ".")
			b.includes = append(b.includes, Relationship[T](path))
			if i == 0 {
				if b.config.CountSuffix != "" {
					b.includes = append(b.includes, Count[T](path+b.config.CountSuffix, path))
				}
				if b.config.ExistsSuffix != "" {
					b.includes = append(b.includes, Exists[T](path+b.config.ExistsSuffix, path))
				}
			}
		}
	}
	return b
}

// DefaultIncludes sets names used when the request contains no includes.
// Defaults must be present in the include allowlist.
func (b Builder[T]) DefaultIncludes(names ...string) Builder[T] {
	b.defaultIncludes = slices.Clone(names)
	return b
}

// AllowedFields sets sparse row columns. Table identifies the root fields[...] key.
func (b Builder[T]) AllowedFields(table string, fields ...string) Builder[T] {
	b.fieldTable = table
	b.fields = slices.Clone(fields)
	return b
}

// Build validates all request names before running callbacks, then returns the
// native query without executing it. Call it repeatedly to branch independently.
func (b Builder[T]) Build(ctx context.Context) (*model.Builder[T], error) { return b.build(ctx, false) }

func (b Builder[T]) build(ctx context.Context, projection bool) (*model.Builder[T], error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	filters := b.request.Filters(b.config)
	filterNames := make([]string, len(b.filters))
	for i, f := range b.filters {
		filterNames[i] = f.name
	}
	if err := validate("filters", slices.Sorted(maps.Keys(filters)), filterNames, b.config.IgnoreUnknownFilters); err != nil {
		return nil, err
	}
	sortNames := make([]string, len(b.sorts))
	for i, s := range b.sorts {
		sortNames[i] = s.name
	}
	requestedSorts := b.request.Sorts(b.config)
	names := slices.Clone(requestedSorts)
	for i := range names {
		names[i] = strings.TrimLeft(names[i], "-")
	}
	if err := validate("sorts", names, sortNames, b.config.IgnoreUnknownSorts); err != nil {
		return nil, err
	}
	includes := b.request.Includes(b.config)
	if len(includes) == 0 {
		includes = b.defaultIncludes
	}
	includeNames := make([]string, len(b.includes))
	for i, include := range b.includes {
		includeNames[i] = include.name
	}
	if err := validate("includes", includes, includeNames, b.config.IgnoreUnknownIncludes); err != nil {
		return nil, err
	}
	fields, err := b.requestedFields()
	if err != nil {
		return nil, err
	}
	if !projection && len(fields) > 0 {
		return nil, ErrModelFields
	}
	if projection && len(includes) > 0 {
		return nil, ErrSelectIncludes
	}
	q := b.subject
	for _, filter := range b.filters {
		value, exists := filters[filter.name]
		if !exists {
			if !filter.hasDefault {
				continue
			}
			value = filter.defaultValue
		}
		q = q.Scope(func(scoped *model.Builder[T]) *model.Builder[T] {
			next, failure := filter.applyValue(ctx, scoped, value, b.config)
			err = failure
			if err != nil {
				return scoped
			}
			return next
		})
		if err != nil {
			return nil, err
		}
	}
	if len(requestedSorts) == 0 {
		for _, sort := range b.defaultSorts {
			q, err = sort.apply(q, sort.descending)
			if err != nil {
				return nil, err
			}
		}
	} else {
		for _, name := range requestedSorts {
			for _, sort := range b.sorts {
				if sort.name == strings.TrimLeft(name, "-") {
					q, err = sort.apply(q, strings.HasPrefix(name, "-"))
					if err != nil {
						return nil, err
					}
					break
				}
			}
		}
	}
	for _, name := range slices.Compact(slices.Clone(includes)) {
		for _, include := range b.includes {
			if include.name == name {
				q, err = include.apply(q)
				if err != nil {
					return nil, err
				}
				break
			}
		}
	}
	return q, nil
}

func validate(kind string, requested, allowed []string, ignore bool) error {
	if ignore {
		return nil
	}
	var unknown []string
	for _, name := range requested {
		if !slices.Contains(allowed, name) {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	slices.Sort(unknown)
	allowed = slices.Clone(allowed)
	slices.Sort(allowed)
	return &QueryError{kind, slices.Compact(unknown), slices.Compact(allowed)}
}

func (b Builder[T]) requestedFields() ([]string, error) {
	var fields []string
	requested := b.request.Fields(b.config)
	for _, table := range slices.Sorted(maps.Keys(requested)) {
		values := requested[table]
		if table != "_" && table != b.fieldTable {
			return nil, ErrRelatedFields
		}
		for _, field := range values {
			qualified := b.fieldTable + "." + field
			if !slices.Contains(b.fields, field) && !slices.Contains(b.fields, qualified) {
				return nil, &QueryError{"fields", []string{qualified}, b.fields}
			}
			fields = append(fields, field)
		}
	}
	return fields, nil
}

// Select returns a sparse native row query. It does not hydrate models or loads.
// With no requested fields, it selects all root columns.
func (b Builder[T]) Select(ctx context.Context) (*db.Query, error) {
	q, err := b.build(ctx, true)
	if err != nil {
		return nil, err
	}
	fields, err := b.requestedFields()
	if err != nil {
		return nil, err
	}
	if len(fields) == 0 {
		fields = []string{"*"}
	}
	return q.Select(fields...), nil
}

// Get fetches matching models with eager loads and aggregates.
func (b Builder[T]) Get(ctx context.Context) ([]T, error) {
	q, err := b.Build(ctx)
	if err != nil {
		return nil, err
	}
	return q.Get(ctx)
}

// First fetches the first model or Laravel's not-found error.
func (b Builder[T]) First(ctx context.Context) (T, error) {
	q, err := b.Build(ctx)
	if err != nil {
		var zero T
		return zero, err
	}
	return q.First(ctx)
}

// Count counts matching models.
func (b Builder[T]) Count(ctx context.Context) (int, error) {
	q, err := b.Build(ctx)
	if err != nil {
		return 0, err
	}
	return q.Count(ctx)
}

// Paginate fetches a native paginator. Apply WithQueryString to preserve filters in links.
func (b Builder[T]) Paginate(ctx context.Context, page pagination.Page) (*pagination.Paginator[T], error) {
	q, err := b.Build(ctx)
	if err != nil {
		return nil, err
	}
	return q.Paginate(ctx, page)
}
