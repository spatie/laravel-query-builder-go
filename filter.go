package querybuilder

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// FilterFunc adds a filter to a native model query. Input values are normalized.
type FilterFunc[T any] func(context.Context, *model.Builder[T], any, string) (*model.Builder[T], error)

// Filter maps a public parameter to trusted column or callback behavior.
// Methods return independent values. Captured callback state remains caller-owned.
type Filter[T any] struct {
	name, column         string
	apply                FilterFunc[T]
	ignored              []any
	defaultValue         any
	hasDefault, nullable bool
	delimiter            *string
}

// CallbackFilter registers application-owned filtering, including scope lookups.
func CallbackFilter[T any](name string, apply FilterFunc[T], column ...string) Filter[T] {
	internal := name
	if len(column) > 0 {
		internal = column[0]
	}
	return Filter[T]{name: name, column: internal, apply: apply}
}

// Exact compares a scalar with equality and a list with IN.
func Exact[T any](name string, column ...string) Filter[T] {
	return CallbackFilter(name, func(_ context.Context, q *model.Builder[T], value any, column string) (*model.Builder[T], error) {
		if values, ok := value.([]any); ok {
			return q.WhereIn(column, values), nil
		}
		if _, ok := scalar(value); value != nil && !ok {
			return nil, &ValueError{Name: name, Value: value}
		}
		return q.Where(column, "=", value), nil
	}, column...)
}

// Partial matches literal, case-insensitive substrings. SQL wildcards are escaped.
func Partial[T any](name string, column ...string) Filter[T] {
	return textFilter[T](name, "%", "%", column...)
}

// BeginsWith matches a literal prefix, using the database's case rules.
func BeginsWith[T any](name string, column ...string) Filter[T] {
	return textFilter[T](name, "", "%", column...)
}

// EndsWith matches a literal suffix, using the database's case rules.
func EndsWith[T any](name string, column ...string) Filter[T] {
	return textFilter[T](name, "%", "", column...)
}

func textFilter[T any](name, before, after string, column ...string) Filter[T] {
	return CallbackFilter(name, func(_ context.Context, q *model.Builder[T], value any, column string) (*model.Builder[T], error) {
		values, ok := value.([]any)
		if !ok {
			values = []any{value}
		}
		var patterns []string
		for _, value := range values {
			text, ok := scalar(value)
			if !ok || text == "" {
				continue
			}
			if before == "%" && after == "%" {
				text = strings.ToLower(text)
			}
			patterns = append(patterns, before+strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(text)+after)
		}
		if len(patterns) == 0 {
			return q, nil
		}
		// Model text clauses cannot specify a literal wildcard escape. A native
		// subquery defers identifier quoting to the executing connection.
		field := column[strings.LastIndex(column, ".")+1:]
		sub := db.TableSub(model.Query[T]().Select(column), "querybuilder_text").Select(field).
			WhereGroupOn(func(conn *db.DB, inner *db.Query) *db.Query {
				quoted := conn.Dialect().Quote("querybuilder_text." + field)
				if before == "%" && after == "%" {
					quoted = "LOWER(" + quoted + ")"
				}
				for _, pattern := range patterns {
					inner = inner.OrWhereRaw(quoted+" LIKE ? ESCAPE '!'", pattern)
				}
				return inner
			})
		return q.WhereIn(column, sub), nil
	}, column...)
}

// Operator compares scalar values or an AND-connected list of comparisons.
// Supported operators are =, !=, <>, <, <=, >, >= and dynamic.
func Operator[T any](name, operator string, column ...string) Filter[T] {
	return CallbackFilter(name, func(_ context.Context, q *model.Builder[T], value any, column string) (*model.Builder[T], error) {
		if !slices.Contains([]string{"=", "!=", "<>", "<", "<=", ">", ">=", "dynamic"}, operator) {
			return nil, fmt.Errorf("querybuilder: invalid operator %q", operator)
		}
		values, ok := value.([]any)
		if !ok {
			values = []any{value}
		}
		for _, value := range values {
			if _, ok := scalar(value); value != nil && !ok {
				return nil, &ValueError{Name: name, Value: value}
			}
			op := operator
			if op == "dynamic" {
				op = "="
				if text, ok := value.(string); ok {
					for _, prefix := range []string{">=", "<=", "!=", "<>", ">", "<", "="} {
						if strings.HasPrefix(text, prefix) {
							op = prefix
							text = strings.TrimPrefix(text, prefix)
							break
						}
					}
					value = text
					if text == "" {
						value = nil
					}
				}
			}
			q = q.Where(column, op, value)
		}
		return q, nil
	}, column...)
}

// RelationFilter maps a public name to a native typed WhereHas constraint.
// The constraint may run at execution time for polymorphic relationships.
// Resolve fallible lookups in CallbackFilter instead.
func RelationFilter[T, R any](name, relation string, constrain func(*model.Builder[R], any) *model.Builder[R]) Filter[T] {
	return CallbackFilter(name, func(_ context.Context, q *model.Builder[T], value any, _ string) (*model.Builder[T], error) {
		return q.WhereHas(relation, func(inner *model.Builder[R]) *model.Builder[R] {
			return constrain(inner, value)
		}), nil
	})
}

// GroupOr matches any member without widening the subject's constraints.
func GroupOr[T any](name string, members ...Filter[T]) Filter[T] { return group(name, true, members) }

// GroupAnd matches all members within one parenthesized group.
func GroupAnd[T any](name string, members ...Filter[T]) Filter[T] { return group(name, false, members) }

func group[T any](name string, or bool, members []Filter[T]) Filter[T] {
	members = slices.Clone(members)
	return CallbackFilter(name, func(ctx context.Context, q *model.Builder[T], value any, _ string) (*model.Builder[T], error) {
		if len(members) == 0 {
			return nil, fmt.Errorf("querybuilder: group %q requires members", name)
		}
		var failure error
		q = q.WhereGroup(func(inner *model.Builder[T]) *model.Builder[T] {
			for _, member := range members {
				add := func(part *model.Builder[T]) *model.Builder[T] {
					if failure != nil {
						return part
					}
					next, err := member.applyValue(ctx, part, value, Config{})
					failure = err
					if err != nil {
						return part
					}
					return next
				}
				if or {
					inner = inner.OrWhereGroup(add)
				} else {
					inner = inner.WhereGroup(add)
				}
			}
			return inner
		})
		return q, failure
	})
}

// Trashed supports a caller-owned nullable deleted-at column. Laravel Go does
// not install a soft-delete scope, so start from an unscoped subject.
func Trashed[T any](name, column string) Filter[T] {
	return CallbackFilter(name, func(_ context.Context, q *model.Builder[T], value any, column string) (*model.Builder[T], error) {
		switch value {
		case "with":
			return q, nil
		case "only":
			return q.WhereNotNull(column), nil
		default:
			return q.WhereNull(column), nil
		}
	}, column).Default("without")
}

// Default sets a value used only when the parameter is absent. Nil enables Nullable.
func (f Filter[T]) Default(value any) Filter[T] {
	f.defaultValue = copyValue(value)
	f.hasDefault = true
	if value == nil {
		f.nullable = true
	}
	return f
}

// UnsetDefault removes the absent-parameter value.
func (f Filter[T]) UnsetDefault() Filter[T] { f.hasDefault = false; f.defaultValue = nil; return f }

// Nullable allows an explicit nil value to reach the filter.
func (f Filter[T]) Nullable() Filter[T] { f.nullable = true; return f }

// Ignore removes matching values, recursively, before invoking a filter.
func (f Filter[T]) Ignore(values ...any) Filter[T] {
	f.ignored = append(slices.Clone(f.ignored), values...)
	return f
}

// Delimiter overrides the global filter delimiter. Empty disables splitting.
func (f Filter[T]) Delimiter(delimiter string) Filter[T] { f.delimiter = &delimiter; return f }

func (f Filter[T]) applyValue(ctx context.Context, q *model.Builder[T], value any, c Config) (*model.Builder[T], error) {
	delimiter := c.Delimiter
	if !c.SplitFilterValues {
		delimiter = ""
	}
	if f.delimiter != nil {
		delimiter = *f.delimiter
	}
	value, keep := f.normalize(value, delimiter)
	if !keep || value == nil && !f.nullable {
		return q, nil
	}
	if f.apply == nil {
		return nil, fmt.Errorf("querybuilder: filter %q has no callback", f.name)
	}
	return f.apply(ctx, q, value, f.column)
}

func (f Filter[T]) normalize(value any, delimiter string) (any, bool) {
	if text, ok := value.(string); ok && delimiter != "" && strings.Contains(text, delimiter) {
		parts := strings.Split(text, delimiter)
		value = make([]any, len(parts))
		for i, part := range parts {
			value.([]any)[i] = part
		}
	}
	switch v := value.(type) {
	case []any:
		out := []any{}
		for _, part := range v {
			if normalized, keep := f.normalize(part, delimiter); keep {
				out = append(out, normalized)
			}
		}
		return out, len(out) > 0
	case map[string]any:
		out := map[string]any{}
		for key, part := range v {
			if normalized, keep := f.normalize(part, delimiter); keep {
				out[key] = normalized
			}
		}
		return out, len(out) > 0
	}
	for _, ignored := range f.ignored {
		if reflect.DeepEqual(value, ignored) {
			return nil, false
		}
		if b, ok := value.(bool); ok && ignored == fmt.Sprint(b) {
			return nil, false
		}
	}
	return value, true
}
