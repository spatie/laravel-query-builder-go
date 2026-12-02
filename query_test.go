package querybuilder_test

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	qb "github.com/spatie/laravel-query-builder-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type User struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Email      string     `json:"email"`
	Score      int        `json:"score"`
	Active     bool       `json:"active"`
	DeletedAt  *time.Time `json:"deleted_at"`
	Posts      []Post     `json:"posts,omitzero" model:"has_many"`
	PostsCount *int       `json:"posts_count,omitzero" model:"count"`
	HasPosts   *bool      `json:"has_posts,omitzero" model:"exists=posts"`
	PostsVotes *int       `json:"posts_votes,omitzero" model:"sum=posts.votes"`
	MinVotes   *int       `json:"min_votes,omitzero" model:"min=posts.votes"`
	MaxVotes   *int       `json:"max_votes,omitzero" model:"max=posts.votes"`
	AvgVotes   *float64   `json:"avg_votes,omitzero" model:"avg=posts.votes"`
}

func (User) TableName() string { return "qb_users" }

type Post struct {
	ID     int64  `json:"id"`
	UserID int64  `json:"user_id"`
	Title  string `json:"title"`
	Votes  int    `json:"votes"`
	User   *User  `json:"user,omitzero" model:"belongs_to"`
}

func (Post) TableName() string { return "qb_posts" }

type Account struct {
	ID     int64
	Label  string `db:"name"`
	Points int    `db:"score"`
}

func (Account) TableName() string { return "qb_users" }

var migrations = []db.Migration{{Name: "create_query_builder_tables", Run: func(ctx context.Context) error {
	if err := db.From(ctx).Schema().Create(ctx, "qb_users", func(t *db.Blueprint) {
		t.ID()
		t.String("name")
		t.String("email")
		t.Integer("score")
		t.Boolean("active")
		t.Timestamp("deleted_at").Nullable()
	}); err != nil {
		return err
	}
	return db.From(ctx).Schema().Create(ctx, "qb_posts", func(t *db.Blueprint) {
		t.ID()
		t.BigInteger("user_id")
		t.String("title")
		t.Integer("votes")
	})
}}}

func app(t testing.TB, pkg laravel.Package, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{pkg}, Drivers: []db.Driver{sqlite.Driver}, Migrations: migrations,
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Get("/users", func(r *web.Request) *web.Response {
				input, err := qb.FromRequest(r.Request)
				if err != nil {
					return web.Abort(400)
				}
				users, err := qb.For(model.Query[User]().Where("active", "=", true), input).Config(qb.From(r)).
					AllowedFilters(qb.Partial[User]("name")).AllowedSorts(qb.FieldSort[User]("score")).
					AllowedIncludes(qb.Relationship[User]("articles", "posts")).Get(r)
				if err != nil {
					return web.Fail(err)
				}
				return web.JSON(users)
			})
			route.Get("/settings", func(r *web.Request) *web.Response { return web.Text(qb.From(r).Delimiter) })
		}},
	}, append([]laraveltest.Option{laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase}, with...)...)
}

func seed(t testing.TB, client *laraveltest.Client) []User {
	t.Helper()
	users := []User{
		{Name: "John", Email: "john@test", Score: 11, Active: true},
		{Name: "Jane", Email: "jane@test", Score: 30, Active: true},
		{Name: "JOHNNY", Email: "johnny@test", Score: 20, Active: false},
		{Name: "Jo%_!\\", Email: "literal@test", Score: 10, Active: true},
	}
	for i := range users {
		if err := model.Create(client.Context(), &users[i]); err != nil {
			t.Fatal(err)
		}
	}
	for _, post := range []Post{{UserID: users[0].ID, Title: "Go", Votes: 3}, {UserID: users[0].ID, Title: "Rust", Votes: 9}, {UserID: users[1].ID, Title: "Go", Votes: 7}} {
		if err := model.Create(client.Context(), &post); err != nil {
			t.Fatal(err)
		}
	}
	return users
}

func input(t testing.TB, query string) qb.Request {
	t.Helper()
	r, err := qb.Parse(query)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func names(users []User) []string {
	out := make([]string, len(users))
	for i, user := range users {
		out[i] = user.Name
	}
	return out
}

func TestHTTPFiltersSortsAndCustomRelationshipAlias(t *testing.T) {
	client := app(t, qb.New())
	seed(t, client)
	client.Get("/users?filter[name]=jo&sort=-score&include=articles").AssertOK().AssertSee("John").AssertSee("Rust").AssertDontSee("JOHNNY").AssertDontSee("Jane")
	client.Get("/users?filter[password]=secret").AssertStatus(400)
	client.Get("/users?sort=name").AssertStatus(400)
	client.Get("/users?include=posts").AssertStatus(400)
}

func TestLiteralTextFiltersAndNativeConstraintPreservation(t *testing.T) {
	client := app(t, qb.New())
	seed(t, client)
	for _, test := range []struct {
		query  string
		filter qb.Filter[User]
		want   []string
	}{
		{"filter[q]=jo", qb.Partial[User]("q", "name"), []string{"John", "Jo%_!\\"}},
		{"filter[q]=Jo%25_!%5C", qb.Partial[User]("q", "name"), []string{"Jo%_!\\"}},
		{"filter[q]=Jo", qb.BeginsWith[User]("q", "name"), []string{"John", "Jo%_!\\"}},
		{"filter[q]=hn", qb.EndsWith[User]("q", "name"), []string{"John"}},
		{"filter[q]=John,Jane", qb.Exact[User]("q", "name"), []string{"John", "Jane"}},
		{"filter[q]='%20OR%201=1--", qb.Partial[User]("q", "name"), []string{}},
	} {
		t.Run(test.query+fmt.Sprint(test.want), func(t *testing.T) {
			users, err := qb.For(model.Query[User]().Where("active", "=", true).OrderBy("id"), input(t, test.query)).AllowedFilters(test.filter).Get(client.Context())
			if err != nil {
				t.Fatal(err)
			}
			if got := names(users); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("got %v, want %v", got, test.want)
			}
		})
	}
}

func TestOperatorsDefaultsIgnoredNullAndGroups(t *testing.T) {
	client := app(t, qb.New())
	seed(t, client)
	for _, test := range []struct {
		query  string
		filter qb.Filter[User]
		want   []string
	}{
		{"filter[score]=>10,<=20", qb.Operator[User]("score", "dynamic"), []string{"John", "JOHNNY"}},
		{"filter[score]=>=20", qb.Operator[User]("score", "dynamic"), []string{"Jane", "JOHNNY"}},
		{"", qb.Exact[User]("active").Default(false), []string{"JOHNNY"}},
		{"filter[active]=true", qb.Exact[User]("active").Default(false), []string{"John", "Jane", "Jo%_!\\"}},
		{"filter[active]=false", qb.Exact[User]("active").Ignore("false"), []string{"John", "Jane", "JOHNNY", "Jo%_!\\"}},
		{"", qb.Exact[User]("deleted_at").Default(nil), []string{"John", "Jane", "JOHNNY", "Jo%_!\\"}},
		{"filter[name]=John,all,Jane", qb.Exact[User]("name").Ignore("all"), []string{"John", "Jane"}},
		{"filter[q]=John", qb.GroupOr("q", qb.Exact[User]("name"), qb.Partial[User]("email")), []string{"John", "JOHNNY"}},
		{"filter[q]=John", qb.GroupAnd("q", qb.Exact[User]("name"), qb.Partial[User]("email")), []string{"John"}},
	} {
		t.Run(test.query+fmt.Sprint(test.want), func(t *testing.T) {
			users, err := qb.For(model.Query[User]().OrderBy("id"), input(t, test.query)).AllowedFilters(test.filter).Get(client.Context())
			if err != nil {
				t.Fatal(err)
			}
			if got := names(users); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("got %v, want %v", got, test.want)
			}
		})
	}
	users, err := qb.For(model.Query[User]().Where("active", "=", true), input(t, "filter[q]=john")).AllowedFilters(qb.GroupOr("q", qb.Partial[User]("name"), qb.Partial[User]("email"))).Get(client.Context())
	if err != nil || !reflect.DeepEqual(names(users), []string{"John"}) {
		t.Fatalf("group leaked tenant constraint: %v %v", names(users), err)
	}
}

func TestCustomIncludesAndCallbackFailures(t *testing.T) {
	client := app(t, qb.New())
	seed(t, client)
	latest := qb.CustomInclude("latestPost", func(q *model.Builder[User]) (*model.Builder[User], error) {
		return q.WithQuery("posts", func(posts *model.Builder[Post]) *model.Builder[Post] {
			return posts.Latest("id").Limit(1)
		}).WithCountQuery("posts", func(posts *model.Builder[Post]) *model.Builder[Post] {
			return posts.Where("votes", ">", 5)
		}), nil
	})
	users, err := qb.For(model.Query[User]().OrderBy("id"), input(t, "include=latestPost")).AllowedIncludes(latest).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 4 || len(users[0].Posts) != 1 || users[0].Posts[0].Title != "Rust" || *users[0].PostsCount != 1 || len(users[1].Posts) != 1 || *users[2].PostsCount != 0 {
		t.Fatalf("custom load or constrained count: %+v", users)
	}
	sentinel := errors.New("application failure")
	for _, query := range []qb.Builder[User]{
		qb.For(model.Query[User](), input(t, "include=broken")).AllowedIncludes(qb.CustomInclude("broken", func(*model.Builder[User]) (*model.Builder[User], error) { return nil, sentinel })),
		qb.For(model.Query[User](), input(t, "sort=broken")).AllowedSorts(qb.CustomSort("broken", func(*model.Builder[User], bool) (*model.Builder[User], error) { return nil, sentinel })),
		qb.For(model.Query[User](), input(t, "filter[q]=x")).AllowedFilters(qb.GroupOr("q", qb.CallbackFilter("broken", func(context.Context, *model.Builder[User], any, string) (*model.Builder[User], error) {
			return nil, sentinel
		}))),
	} {
		if _, err := query.Get(client.Context()); !errors.Is(err, sentinel) {
			t.Fatalf("callback failure lost: %v", err)
		}
	}
	users, err = qb.For(model.Query[User]().Where("active", "=", false), input(t, "filter[q]=x")).
		AllowedFilters(qb.CallbackFilter("q", func(_ context.Context, q *model.Builder[User], _ any, _ string) (*model.Builder[User], error) {
			return q.Where("name", "=", "John").OrWhere("name", "=", "JOHNNY"), nil
		})).Get(client.Context())
	if err != nil || !reflect.DeepEqual(names(users), []string{"JOHNNY"}) {
		t.Fatalf("callback OR widened application constraints: %v %v", names(users), err)
	}
}

func TestRelationsAggregatesPaginationAndCustomScopes(t *testing.T) {
	client := app(t, qb.New())
	seed(t, client)
	query := qb.For(model.Query[User](), input(t, "filter[title]=Go&include=posts,postsCount,postsExists,total,min,max,avg&sort=-score")).
		AllowedFilters(qb.RelationFilter[User]("title", "posts", func(q *model.Builder[Post], value any) *model.Builder[Post] {
			return q.Where("title", "=", value)
		})).
		AllowedSorts(qb.FieldSort[User]("score")).IncludeRelations("posts").
		AllowedIncludes(qb.Relationship[User]("posts"), qb.Count[User]("postsCount", "posts"), qb.Exists[User]("postsExists", "posts"),
			qb.Aggregate[User]("total", "sum", "posts", "votes"), qb.Aggregate[User]("min", "min", "posts", "votes"),
			qb.Aggregate[User]("max", "max", "posts", "votes"), qb.Aggregate[User]("avg", "avg", "posts", "votes"))
	page, err := query.Paginate(client.Context(), pagination.Page{Number: 2, Size: 1})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total() != 2 || len(page.Items()) != 1 {
		t.Fatalf("wrong page: %v", page)
	}
	user := page.Items()[0]
	if user.Name != "John" || len(user.Posts) != 2 || *user.PostsCount != 2 || !*user.HasPosts || *user.PostsVotes != 12 || *user.MinVotes != 3 || *user.MaxVotes != 9 || *user.AvgVotes != 6 {
		t.Fatalf("wrong aggregate result: %+v", user)
	}
	custom := qb.CallbackFilter("popular", func(ctx context.Context, q *model.Builder[User], value any, _ string) (*model.Builder[User], error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return q.Where("score", ">", value), nil
	})
	users, err := qb.For(model.Query[User](), input(t, "filter[popular]=20")).AllowedFilters(custom).Get(client.Context())
	if err != nil || !reflect.DeepEqual(names(users), []string{"Jane"}) {
		t.Fatalf("custom scope: %v %v", names(users), err)
	}
}

func TestUnknownNamesAreValidatedBeforeCallbacksAndErrorsPropagate(t *testing.T) {
	client := app(t, qb.New())
	seed(t, client)
	sentinel := errors.New("callback failed")
	callback := qb.CallbackFilter("name", func(_ context.Context, q *model.Builder[User], _ any, _ string) (*model.Builder[User], error) {
		return nil, sentinel
	})
	for _, query := range []string{"filter[name]=x&sort=secret", "filter[name]=x&include=secret", "filter[name]=x&fields=secret"} {
		_, err := qb.For(model.Query[User](), input(t, query)).AllowedFilters(callback).Build(client.Context())
		var invalid *qb.QueryError
		if !errors.As(err, &invalid) {
			t.Fatalf("want allowlist error, got %v", err)
		}
	}
	_, err := qb.For(model.Query[User](), input(t, "filter[name]=x")).AllowedFilters(callback).Get(client.Context())
	if !errors.Is(err, sentinel) {
		t.Fatalf("lost callback error: %v", err)
	}
	ctx, cancel := context.WithCancel(client.Context())
	cancel()
	_, err = qb.For(model.Query[User](), qb.Request{}).Get(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("lost cancellation: %v", err)
	}
	c := qb.DefaultConfig()
	c.IgnoreUnknownFilters = true
	c.IgnoreUnknownSorts = true
	c.IgnoreUnknownIncludes = true
	users, err := qb.For(model.Query[User](), input(t, "filter[secret]=bad&filter[name]=Jane&sort=secret&include=secret")).Config(c).AllowedFilters(qb.Exact[User]("name")).Get(client.Context())
	if err != nil || !reflect.DeepEqual(names(users), []string{"Jane"}) {
		t.Fatalf("ignored names: %v %v", names(users), err)
	}
}

func TestSparseRowsAndExplicitModelLimitations(t *testing.T) {
	client := app(t, qb.New())
	seed(t, client)
	query := qb.For(model.Query[User]().Where("active", "=", true).OrderBy("id"), input(t, "fields[qb_users]=id,name")).AllowedFields("qb_users", "id", "name")
	rows, err := query.Select(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	type Row struct {
		ID   int64
		Name string
	}
	result, err := rows.Get[Row](client.Context())
	if err != nil || len(result) != 3 || result[0].Name != "John" {
		t.Fatalf("projection: %v %v", result, err)
	}
	if _, err := query.Get(client.Context()); !errors.Is(err, qb.ErrModelFields) {
		t.Fatalf("model field projection silently ignored: %v", err)
	}
	if _, err := qb.For(model.Query[User](), input(t, "fields=name")).AllowedFields("qb_users", "id").Select(client.Context()); err == nil {
		t.Fatal("unallowed field accepted")
	}
	if _, err := qb.For(model.Query[User](), input(t, "fields[posts]=title")).AllowedFields("qb_users", "posts.title").Get(client.Context()); !errors.Is(err, qb.ErrRelatedFields) {
		t.Fatalf("related fields ignored: %v", err)
	}
	if _, err := qb.For(model.Query[User](), input(t, "include=posts")).IncludeRelations("posts").Select(client.Context()); !errors.Is(err, qb.ErrSelectIncludes) {
		t.Fatalf("includes dropped: %v", err)
	}
	rows = rows.On(db.From(client.Context()))
	result, err = rows.Get[Row](t.Context())
	if err != nil || len(result) != 3 || result[0].Name != "John" {
		t.Fatalf("explicit sparse connection: %v %v", result, err)
	}
}

func TestConfigIsAppScopedAndCodeOverridesEnvironment(t *testing.T) {
	pkg := qb.New()
	first := app(t, pkg, laraveltest.Env(map[string]string{"QUERY_BUILDER_DELIMITER": "|"}))
	second := app(t, pkg, laraveltest.Env(map[string]string{"QUERY_BUILDER_DELIMITER": ";"}))
	first.Get("/settings").AssertOK().AssertSee("|")
	second.Get("/settings").AssertOK().AssertSee(";")
	third := app(t, qb.New(func(c *qb.Config) { c.Delimiter = "~" }), laraveltest.Env(map[string]string{"QUERY_BUILDER_DELIMITER": "|"}))
	third.Get("/settings").AssertOK().AssertSee("~")
}

func TestRequestParsingAndImmutability(t *testing.T) {
	r, err := qb.FromRequest(httptest.NewRequest("GET", "/?filter[active]=false&filter[id][]=2&filter[id][]=7&fields[users][]=id&fields[users][]=name&sort=-score,name", nil))
	if err != nil {
		t.Fatal(err)
	}
	c := qb.DefaultConfig()
	if got := r.Filters(c); !reflect.DeepEqual(got, map[string]any{"active": false, "id": []any{"2", "7"}}) {
		t.Fatalf("filters: %#v", got)
	}
	if got := r.Fields(c); !reflect.DeepEqual(got, map[string][]string{"users": {"id", "name"}}) {
		t.Fatalf("fields: %#v", got)
	}
	if got := r.Sorts(c); !reflect.DeepEqual(got, []string{"-score", "name"}) {
		t.Fatalf("sorts: %v", got)
	}
	data := map[string]any{"filter": map[string]any{"name": "John"}}
	r = qb.RequestData(data)
	data["filter"].(map[string]any)["name"] = "Jane"
	if got := r.Filters(c)["name"]; got != "John" {
		t.Fatalf("input mutated: %v", got)
	}
	for _, query := range []string{"filter[a", "filter[a]tail=x", "filter[a][10001]=x", "filter" + strings.Repeat("[x]", 33) + "=a", "filter[a]=%zz"} {
		if _, err := qb.Parse(query); err == nil {
			t.Fatalf("accepted malformed query %q", query)
		}
	}
}

func Example() {
	request, _ := qb.Parse("filter[name]=John&sort=-score")
	query := qb.For(model.Query[User](), request).
		AllowedFilters(qb.Partial[User]("name")).
		AllowedSorts(qb.FieldSort[User]("score"))
	fmt.Printf("%T\n", query)
	// Output: querybuilder.Builder[github.com/spatie/laravel-query-builder-go_test.User]
}

func TestDefaultsBranchingAndRelatedQueries(t *testing.T) {
	client := app(t, qb.New())
	users := seed(t, client)
	base := qb.For(model.Query[User]().OrderBy("id"), qb.Request{})
	filtered := base.AllowedFilters(qb.Exact[User]("name").Default("Jane"))
	got, err := filtered.Get(client.Context())
	if err != nil || !reflect.DeepEqual(names(got), []string{"Jane"}) {
		t.Fatalf("branch: %v %v", names(got), err)
	}
	got, err = base.Get(client.Context())
	if err != nil || len(got) != 4 {
		t.Fatalf("base mutated: %v %v", got, err)
	}
	customSort := qb.CustomSort("-ranking", func(q *model.Builder[User], descending bool) (*model.Builder[User], error) {
		if descending {
			return q.OrderByDesc("score"), nil
		}
		return q.OrderBy("score"), nil
	})
	defaulted := qb.For(model.Query[User](), qb.Request{}).DefaultSorts(customSort).IncludeRelations("posts.user").DefaultIncludes("posts.user")
	got, err = defaulted.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(names(got), []string{"Jane", "JOHNNY", "John", "Jo%_!\\"}) || got[0].Posts[0].User.Name != "Jane" {
		t.Fatalf("default sort and nested load: %+v", got)
	}
	_, err = qb.For(model.Query[User](), input(t, "sort=ranking")).DefaultSorts(customSort).Get(client.Context())
	var invalid *qb.QueryError
	if !errors.As(err, &invalid) {
		t.Fatalf("default exposed as request sort: %v", err)
	}
	posts, err := qb.For(model.Related[Post](&users[0], "posts"), input(t, "filter[title]=Go")).AllowedFilters(qb.Exact[Post]("title")).Get(client.Context())
	if err != nil || len(posts) != 1 || posts[0].UserID != users[0].ID {
		t.Fatalf("related subject: %v %v", posts, err)
	}
}

func TestDelimitersGroupsAndNormalizedCallbackValues(t *testing.T) {
	client := app(t, qb.New())
	seed(t, client)
	c := qb.DefaultConfig()
	c.SplitFilterValues = false
	query := qb.For(model.Query[User](), input(t, "filter[q]=John,Jane")).Config(c).
		AllowedFilters(qb.GroupOr("q", qb.Exact[User]("name"), qb.Exact[User]("email")))
	got, err := query.Get(client.Context())
	if err != nil || len(got) != 0 {
		t.Fatalf("group split disabled input: %v %v", got, err)
	}
	c.Parameters.Filter = "search"
	c.Parameters.Sort = "order"
	c.Delimiter = "|"
	got, err = qb.For(model.Query[User](), input(t, "search[name]=John|Jane&order=-score")).Config(c).
		AllowedFilters(qb.Exact[User]("name").Delimiter("|")).AllowedSorts(qb.FieldSort[User]("score")).Get(client.Context())
	if err != nil || !reflect.DeepEqual(names(got), []string{"Jane", "John"}) {
		t.Fatalf("delimiter override: %v %v", names(got), err)
	}
	var captured any
	callback := qb.CallbackFilter("tree", func(_ context.Context, q *model.Builder[User], value any, _ string) (*model.Builder[User], error) {
		captured = value
		return q, nil
	}).Ignore("skip")
	_, err = qb.For(model.Query[User](), qb.RequestData(map[string]any{"filter": map[string]any{"tree": []any{"true", []any{"skip", "false"}}}})).AllowedFilters(callback).Build(client.Context())
	if err != nil || !reflect.DeepEqual(captured, []any{true, []any{false}}) {
		t.Fatalf("callback normalization: %#v %v", captured, err)
	}
}

func TestCustomModelsConnectionsSoftDeleteAndFailures(t *testing.T) {
	client := app(t, qb.New())
	users := seed(t, client)
	now := time.Now()
	if err := model.Update(client.Context(), &users[1], db.Values{"deleted_at": now}); err != nil {
		t.Fatal(err)
	}
	query := qb.For(model.Query[Account]().On(db.From(client.Context())), input(t, "filter[name]=Jane")).AllowedFilters(qb.Partial[Account]("name"))
	accounts, err := query.Get(t.Context())
	if err != nil || len(accounts) != 1 || accounts[0].ID != users[1].ID || accounts[0].Label != "Jane" || accounts[0].Points != 30 {
		t.Fatalf("replacement model or explicit connection lost: %v %v", accounts, err)
	}
	for _, test := range []struct {
		query string
		want  int
	}{{"", 3}, {"filter[trashed]=with", 4}, {"filter[trashed]=only", 1}} {
		count, err := qb.For(model.Query[User]().On(db.From(client.Context())), input(t, test.query)).AllowedFilters(qb.Trashed[User]("trashed", "deleted_at")).Count(client.Context())
		if err != nil || count != test.want {
			t.Fatalf("trashed %q: %d %v", test.query, count, err)
		}
	}
	_, err = qb.For(model.Query[User](), qb.RequestData(map[string]any{"filter": map[string]any{"score": map[string]any{"bad": "shape"}}})).AllowedFilters(qb.Operator[User]("score", ">=")).Get(client.Context())
	var invalid *qb.ValueError
	if !errors.As(err, &invalid) {
		t.Fatalf("invalid operator value: %v", err)
	}
}

func FuzzParse(f *testing.F) {
	for _, query := range []string{"filter[name]=John", "0=x", "filter[id][]=1", "filter[id][10001]=x", "fields[users]=id,name", "x[]=y&x=z", "filter[a][9999999999999999999999999]=x"} {
		f.Add(query)
	}
	f.Fuzz(func(t *testing.T, query string) {
		if len(query) > 8192 {
			t.Skip()
		}
		r, err := qb.Parse(query)
		if err != nil {
			return
		}
		c := qb.DefaultConfig()
		r.Filters(c)
		r.Fields(c)
		r.Sorts(c)
		r.Includes(c)
		r.Appends(c)
	})
}
