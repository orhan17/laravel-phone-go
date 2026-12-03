package phone_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	phone "github.com/orhan17/laravel-phone-go"
)

func TestNumberColumnStoresE164(t *testing.T) {
	app := newApp(t, phone.New())
	ctx := app.Context()

	user := User{
		Name:  "Taylor",
		Phone: mustParse(t, "012/34.56.78", "BE"),
		Home:  phone.RawNumber{Number: "0470 12 34 56", Country: "BE"},
	}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatal(err)
	}
	app.AssertDatabaseHas("users", db.Values{"phone": "+3212345678", "fax": nil, "home_number": "0470 12 34 56", "home_country": "BE"})

	found, err := model.Find[User](ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if found.Phone.E164() != "+3212345678" || found.Phone.Country() != "BE" || found.Phone.National() != "012 34 56 78" || found.Fax != nil {
		t.Errorf("found phone %v (%s), fax %v", found.Phone, found.Phone.Country(), found.Fax)
	}
	home, err := found.Home.Parse()
	if err != nil || home.E164() != "+32470123456" || home.Raw() != "0470 12 34 56" {
		t.Errorf("home = %v, %v", home, err)
	}

	fax := mustParse(t, "+32 12 34 56 79")
	if err := model.Update(ctx, &found, db.Values{"fax": fax}); err != nil {
		t.Fatal(err)
	}
	app.AssertDatabaseHas("users", db.Values{"fax": "+3212345679"})

	matching, err := model.Query[User]().WhereEq("phone", mustParse(t, "012 34 56 78", "BE")).Get(ctx)
	if err != nil || len(matching) != 1 || matching[0].Fax.E164() != "+3212345679" {
		t.Errorf("WhereEq = %v, %v", matching, err)
	}
}

func TestNumberColumnIsNullForTheZeroNumber(t *testing.T) {
	app := newApp(t, phone.New())

	user := User{Name: "Abigail"}
	if err := model.Create(app.Context(), &user); err != nil {
		t.Fatal(err)
	}
	app.AssertDatabaseHas("users", db.Values{"name": "Abigail", "phone": nil, "fax": nil})

	found, err := model.Find[User](app.Context(), user.ID)
	if err != nil || !found.Phone.IsZero() || found.Fax != nil {
		t.Errorf("found %+v, %v", found, err)
	}
}

func TestNumberColumnRefusesANationalNumber(t *testing.T) {
	app := newApp(t, phone.New())

	if err := db.Table("users").Insert(app.Context(), db.Values{"name": "Jess", "phone": "012 34 56 78"}); err != nil {
		t.Fatal(err)
	}
	users, err := model.Query[User]().Get(app.Context())
	if !errors.Is(err, phone.ErrUnparsable) {
		t.Errorf("Get = %v, %v, want ErrUnparsable", users, err)
	}
}

func TestModelJSON(t *testing.T) {
	app := newApp(t, phone.New())

	user := User{Name: "Taylor", Phone: mustParse(t, "+32 12 34 56 78"), Home: phone.RawNumber{Number: "012 34 56 78", Country: "BE"}}
	if err := model.Create(app.Context(), &user); err != nil {
		t.Fatal(err)
	}

	app.GetJSON(fmt.Sprintf("/api/users/%d", user.ID)).AssertOK().AssertJSON(map[string]any{
		"phone": "+3212345678",
		"fax":   nil,
		"home":  map[string]any{"number": "012 34 56 78", "country": "BE"},
	})
}

// TestNumberColumnInAFileDatabase stores a number in a SQLite file and reads
// it back with a second application, outside a test transaction.
func TestNumberColumnInAFileDatabase(t *testing.T) {
	url := laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite://" + filepath.Join(t.TempDir(), "database.sqlite")})

	first := newAppWith(t, phone.New(), url)
	first.Command("migrate").AssertSuccessful()
	user := User{Name: "Taylor", Phone: mustParse(t, "0470 12 34 56", "BE")}
	if err := model.Create(first.Context(), &user); err != nil {
		t.Fatal(err)
	}

	second := newAppWith(t, phone.New(), url)
	found, err := model.Find[User](second.Context(), user.ID)
	if err != nil || found.Phone.E164() != "+32470123456" || !found.Phone.IsOfType(phone.Mobile) {
		t.Errorf("found %v, %v", found.Phone, err)
	}
}
