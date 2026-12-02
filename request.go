package querybuilder

import (
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/str"
)

// Request holds explicit request input. Its data is copied when constructed.
type Request struct{ data map[string]any }

// RequestData accepts already-decoded input, including JSON bodies.
func RequestData(data map[string]any) Request {
	out := make(map[string]any, len(data))
	for k, v := range data {
		out[k] = copyValue(v)
	}
	return Request{out}
}

// FromRequest reads only URL query parameters, without consuming the body.
func FromRequest(r *http.Request) (Request, error) { return Parse(r.URL.RawQuery) }

// Parse reads bracketed URL parameters. Lists accept [] or numeric indexes.
// Nesting is limited to 32 levels and numeric indexes to 10,000.
func Parse(query string) (Request, error) {
	values, err := url.ParseQuery(strings.TrimPrefix(query, "?"))
	if err != nil {
		return Request{}, err
	}
	data := map[string]any{}
	for _, key := range slices.Sorted(maps.Keys(values)) {
		parts := strings.Split(key, "[")
		_, numericRoot := strconv.Atoi(parts[0])
		if parts[0] == "" || numericRoot == nil || strings.Contains(parts[0], "]") || len(parts) > 32 {
			return Request{}, fmt.Errorf("querybuilder: malformed parameter %q", key)
		}
		for i := 1; i < len(parts); i++ {
			if !strings.HasSuffix(parts[i], "]") || strings.Count(parts[i], "]") != 1 {
				return Request{}, fmt.Errorf("querybuilder: malformed parameter %q", key)
			}
			parts[i] = strings.TrimSuffix(parts[i], "]")
			if n, err := strconv.ParseUint(parts[i], 10, 64); err == nil && n > 10000 {
				return Request{}, fmt.Errorf("querybuilder: array index too large")
			}
		}
		var root any = data
		for _, value := range values[key] {
			root, err = insert(root, parts, value)
			if err != nil {
				return Request{}, err
			}
		}
		data = root.(map[string]any)
	}
	return Request{data}, nil
}

func insert(target any, parts []string, value any) (any, error) {
	if len(parts) == 0 {
		return value, nil
	}
	part := parts[0]
	index, numeric := strconv.Atoi(part)
	if part == "" || numeric == nil {
		if index < 0 || index > 10000 {
			return nil, fmt.Errorf("querybuilder: invalid array index")
		}
		items, _ := target.([]any)
		if part == "" {
			index = len(items)
		}
		if index > 10000 {
			return nil, fmt.Errorf("querybuilder: array index too large")
		}
		for len(items) <= index {
			items = append(items, nil)
		}
		item, err := insert(items[index], parts[1:], value)
		if err != nil {
			return nil, err
		}
		items[index] = item
		return items, nil
	}
	object, _ := target.(map[string]any)
	if object == nil {
		object = map[string]any{}
	}
	item, err := insert(object[part], parts[1:], value)
	if err != nil {
		return nil, err
	}
	object[part] = item
	return object, nil
}

func copyValue(v any) any {
	switch v := v.(type) {
	case map[string]any:
		return RequestData(v).data
	case []any:
		out := make([]any, len(v))
		for i, value := range v {
			out[i] = copyValue(value)
		}
		return out
	case []string:
		out := make([]any, len(v))
		for i, value := range v {
			out[i] = value
		}
		return out
	default:
		return v
	}
}

// Filters returns normalized filter values. Boolean strings become booleans.
func (r Request) Filters(c Config) map[string]any {
	data := r.data
	if c.Parameters.Filter != "" {
		data, _ = data[c.Parameters.Filter].(map[string]any)
	}
	out := map[string]any{}
	for k, v := range data {
		out[k] = booleans(v)
	}
	return out
}

func booleans(v any) any {
	switch v := v.(type) {
	case string:
		if v == "true" {
			return true
		}
		if v == "false" {
			return false
		}
	case []any:
		out := make([]any, len(v))
		for i, x := range v {
			out[i] = booleans(x)
		}
		return out
	case map[string]any:
		out := map[string]any{}
		for k, x := range v {
			out[k] = booleans(x)
		}
		return out
	}
	return v
}

// Sorts returns ordered sort names, retaining descending prefixes.
func (r Request) Sorts(c Config) []string { return list(r.data[c.Parameters.Sort], c.Delimiter) }

// Includes returns requested relationship names.
func (r Request) Includes(c Config) []string { return list(r.data[c.Parameters.Include], c.Delimiter) }

// Appends returns application-owned response attribute names. Queries do not apply them.
func (r Request) Appends(c Config) []string { return list(r.data[c.Parameters.Append], c.Delimiter) }

func scalar(v any) (string, bool) {
	switch v := v.(type) {
	case nil, []any, map[string]any:
		return "", false
	case string:
		return v, true
	case bool:
		if v {
			return "1", true
		}
		return "", true
	default:
		switch reflect.TypeOf(v).Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
			reflect.Float32, reflect.Float64, reflect.String:
			return fmt.Sprint(v), true
		}
		return "", false
	}
}

func list(v any, delimiter string) []string {
	if values, ok := v.([]any); ok {
		var out []string
		for _, value := range values {
			if s, ok := scalar(value); ok && s != "" && s != "0" {
				out = append(out, s)
			}
		}
		return out
	}
	s, ok := scalar(v)
	if !ok || s == "" {
		return nil
	}
	parts := []string{s}
	if delimiter != "" {
		parts = strings.Split(s, delimiter)
	}
	return slices.DeleteFunc(parts, func(s string) bool { return s == "" || s == "0" })
}

// Fields groups requested fields by table. Unqualified fields use the key "_".
func (r Request) Fields(c Config) map[string][]string {
	out := map[string][]string{}
	add := func(table, field string) {
		field = field[strings.LastIndex(field, ".")+1:]
		if c.SnakeCaseFields {
			field = str.Snake(field)
		}
		out[table] = append(out[table], field)
	}
	v := r.data[c.Parameters.Fields]
	if tables, ok := v.(map[string]any); ok {
		for table, fields := range tables {
			for _, field := range list(fields, c.Delimiter) {
				add(table, field)
			}
		}
		return out
	}
	for _, field := range list(v, c.Delimiter) {
		table := "_"
		if i := strings.LastIndex(field, "."); i >= 0 {
			table = field[:i]
		}
		add(table, field)
	}
	return out
}
