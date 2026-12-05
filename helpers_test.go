package phone_test

import (
	"context"
	"io/fs"
	"net/http"
	"testing"
	"testing/fstest"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	phone "github.com/orhan17/laravel-phone-go"
)

// User stores a number in E.164, an optional one, and one as typed.
type User struct {
	ID        int64           `json:"id"`
	Name      string          `json:"name"`
	Phone     phone.Number    `json:"phone"`
	Fax       *phone.Number   `json:"fax"`
	Home      phone.RawNumber `json:"home" db:",embed"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("phone").Nullable()
		table.String("fax").Nullable()
		table.String("home_number").Default("")
		table.String("home_country").Default("")
		table.Timestamps()
	})
}

// phoneForm is validated with the rule the test app holds.
type phoneForm struct {
	Phone        string `json:"phone"`
	PhoneCountry string `json:"phone_country"`
	SomeCountry  string `json:"some_country"`
	rule         phone.Rule
}

func (f *phoneForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Phone, f.rule))
}

// listForm validates each of its phones with the test app's rule, and each
// contact with the rule's zero value.
type listForm struct {
	Phones   []string  `json:"phones"`
	Country  string    `json:"country"`
	Contacts []contact `json:"contacts"`
	rule     phone.Rule
}

func (f *listForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Phones, rule.Each(f.rule)))
}

type contact struct {
	Phone        string `json:"phone"`
	PhoneCountry string `json:"phone_country"`
}

func (c *contact) Rules() validation.Rules {
	return validation.For(c, rule.Field(&c.Phone, phone.Rule{}))
}

// signUp is a browser form with a required mobile number.
type signUp struct {
	Phone        string `json:"phone"`
	PhoneCountry string `json:"phone_country"`
}

func (f *signUp) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Phone, rule.Required, phone.Rule{}.Mobile()))
}

// testApp is an application with routes that validate with rule.
type testApp struct {
	*laraveltest.Client
	rule phone.Rule
}

var views = fstest.MapFS{
	"show.html": {Data: []byte(`{{phone .Number}}|{{phone .Number "national"}}|{{phone .Pointer "INTERNATIONAL"}}|{{phone .Text "BE" "rfc3966"}}|{{phone .Typo}}|{{phone .Raw "e164"}}|{{phone .BadRaw "NL"}}|{{phone .Nil}}|{{phone .Zero}}`)},
	"bad.html":  {Data: []byte(`{{phone .Number "nowhere"}}`)},
	"odd.html":  {Data: []byte(`{{phone 42}}`)},
	"raw.html":  {Data: []byte(`{{phone .Pointer "e164"}}|{{phone .Nil}}`)},
}

func laraveltestEnv(name, value string) laraveltest.Option {
	return laraveltest.Env(map[string]string{name: value})
}

// newApp returns an application that installs pkg, unless it is nil, with
// a fresh in-memory SQLite database.
func newApp(t testing.TB, pkg *phone.Phone, with ...laraveltest.Option) *testApp {
	t.Helper()

	return newAppWith(t, pkg, append([]laraveltest.Option{
		laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}),
		laraveltest.RefreshDatabase,
	}, with...)...)
}

func newAppWith(t testing.TB, pkg *phone.Phone, with ...laraveltest.Option) *testApp {
	t.Helper()

	app := &testApp{}
	// The views call the package's phone function, so an application
	// without the package has none.
	var packages []laravel.Package
	var pages fs.FS
	if pkg != nil {
		packages, pages = append(packages, pkg), views
	}

	app.Client = laraveltest.New(t, laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver},
		Packages:   packages,
		Views:      pages,
		Migrations: []db.Migration{{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable}},
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Post("/check", func(r *web.Request) *web.Response {
					form := phoneForm{rule: app.rule}
					if err := r.ValidateInto(&form); err != nil {
						return web.Fail(err)
					}

					return web.Text("valid")
				})
				route.Post("/list", func(r *web.Request) *web.Response {
					form := listForm{rule: app.rule}
					if err := r.ValidateInto(&form); err != nil {
						return web.Fail(err)
					}

					return web.Text("valid")
				})
				route.Get("/users/{id}", func(r *web.Request) *web.Response {
					user, err := model.Find[User](r, r.PathValue("id"))
					if err != nil {
						return web.Fail(err)
					}

					return web.JSON(user)
				})
			},
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/sign-up", func(*web.Request) *web.Response { return web.Text("form") })
				route.Post("/sign-up", func(r *web.Request) *web.Response {
					form, err := r.Validate[signUp]()
					if err != nil {
						return web.Fail(err)
					}
					number, err := phone.Parse(form.Phone, form.PhoneCountry)
					if err != nil {
						return web.Fail(err)
					}
					user := User{Name: "Taylor", Phone: number, Home: phone.RawNumber{Number: form.Phone, Country: form.PhoneCountry}}
					if err := model.Create(r, &user); err != nil {
						return web.Fail(err)
					}

					return web.Redirect("/sign-up")
				})
				route.Get("/show", func(*web.Request) *web.Response {
					number, _ := phone.Parse("+3212345678")
					fax, _ := phone.Parse("+3212345679")

					return web.View("show", map[string]any{
						"Number":  number,
						"Pointer": &fax,
						"Text":    "012 34 56 78",
						"Typo":    "012 34",
						"Raw":     phone.RawNumber{Number: "0470 12 34 56", Country: "BE"},
						"BadRaw":  phone.RawNumber{Number: "012 34 56 78"},
						"Nil":     (*phone.Number)(nil),
						"Zero":    phone.Number{},
					})
				})
				route.Get("/bad", func(*web.Request) *web.Response {
					number, _ := phone.Parse("+3212345678")

					return web.View("bad", map[string]any{"Number": number})
				})
				route.Get("/odd", func(*web.Request) *web.Response { return web.View("odd", nil) })
				route.Get("/show-raw", func(*web.Request) *web.Response {
					return web.View("raw", map[string]any{
						"Pointer": &phone.RawNumber{Number: "0470 12 34 56", Country: "BE"},
						"Nil":     (*phone.RawNumber)(nil),
					})
				})
			},
		},
	}, with...)

	return app
}

// validates reports whether data passes rule at /check.
func (a *testApp) validates(t testing.TB, rule phone.Rule, data map[string]any) bool {
	t.Helper()

	a.rule = rule
	res := a.PostJSON("/api/check", data)
	switch res.Status {
	case http.StatusOK:
		return true
	case http.StatusUnprocessableEntity:
		res.AssertInvalid("phone")
		return false
	}
	t.Fatalf("POST /api/check %v answered %d: %s", data, res.Status, res.Body)

	return false
}
