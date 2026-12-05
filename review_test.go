package phone_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	phone "github.com/orhan17/laravel-phone-go"
)

func TestANumberWithoutARegionIsStoredAndReadBack(t *testing.T) {
	app := newApp(t, phone.New())
	ctx := app.Context()

	// +1 555 555 5555 has no region, but the lenient rule passes it.
	number, err := phone.ParseLenient("+1 555 555 5555")
	if err != nil {
		t.Fatal(err)
	}
	if number.Country() != "" {
		t.Fatalf("the number's country is %q, want none", number.Country())
	}
	if !app.validates(t, phone.Rule{}.Lenient(), map[string]any{"phone": "+1 555 555 5555"}) {
		t.Fatal("the lenient rule refused the number")
	}

	user := User{Name: "Taylor", Phone: number}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatalf("Create = %v", err)
	}
	app.AssertDatabaseHas("users", db.Values{"phone": "+15555555555"})
	users, err := model.Query[User]().Get(ctx)
	if err != nil || len(users) != 1 || users[0].Phone.E164() != "+15555555555" {
		t.Errorf("Get = %v, %v", users, err)
	}

	encoded, err := json.Marshal(number)
	if err != nil {
		t.Fatal(err)
	}
	var decoded phone.Number
	if err := json.Unmarshal(encoded, &decoded); err != nil || !decoded.Equals(number) {
		t.Errorf("JSON round trip = %v, %v", decoded, err)
	}

	// A national number still can't be stored text.
	if err := json.Unmarshal([]byte(`"012 34 56 78"`), &decoded); !errors.Is(err, phone.ErrUnparsable) {
		t.Errorf("a national number in JSON = %v, want ErrUnparsable", err)
	}
}

func TestTheCountryFieldCantWidenTheRulesCountries(t *testing.T) {
	app := newApp(t, nil)
	runRuleCases(t, app, []ruleCase{
		{"international of another country", phone.Rule{}.Country("BE"), number("+1 201 555 0123", "phone_country", "US"), false},
		{"national of another country", phone.Rule{}.Country("BE"), number("201 555 0123", "phone_country", "US"), false},
		{"field picks one of the countries", phone.Rule{}.Country("BE", "NL"), number("06 12345678", "phone_country", "nl"), true},
		{"field outside the countries is ignored", phone.Rule{}.Country("BE"), number("012 34 56 78", "phone_country", "US"), true},
		// Without Country, the field's country is the user's, as in Laravel.
		{"field without countries", phone.Rule{}, number("201 555 0123", "phone_country", "US"), true},
	})
}

func TestRuleParseUsesTheRulesCountriesAndLeniency(t *testing.T) {
	app := newApp(t, phone.New(), laraveltestEnv("PHONE_DEFAULT_COUNTRIES", "BE"))
	ctx := app.Context()

	cases := []struct {
		name            string
		rule            phone.Rule
		number, country string
		e164            string
	}{
		{"default countries", phone.Rule{}, "012 34 56 78", "", "+3212345678"},
		{"the country field", phone.Rule{}, "06 12345678", "NL", "+31612345678"},
		{"lenient", phone.Rule{}.Lenient().Country("BE"), "0400 00 00 00", "", "+32400000000"},
		{"international", phone.Rule{}.Country("NL").International(), "+32 12 34 56 78", "", "+3212345678"},
	}
	for _, c := range cases {
		if !app.validates(t, c.rule, number(c.number, "phone_country", c.country)) {
			t.Errorf("%s: the rule refused %q", c.name, c.number)
			continue
		}
		got, err := c.rule.Parse(ctx, c.number, c.country)
		if err != nil || got.E164() != c.e164 {
			t.Errorf("%s: Parse = %v, %v, want %s", c.name, got, err, c.e164)
		}
	}

	// A country outside the rule's countries doesn't count.
	if got, err := (phone.Rule{}.Country("BE")).Parse(ctx, "06 12345678", "NL"); err == nil && got.Country() == "NL" {
		t.Errorf("Parse used NL outside the rule's countries: %v", got)
	}
}

func TestLenientParsingPrefersTheCountryTheNumberIsValidIn(t *testing.T) {
	n, err := phone.ParseLenient("012345678", "NL", "BE")
	if err != nil {
		t.Fatal(err)
	}
	if n.Country() != "BE" || n.E164() != "+3212345678" {
		t.Errorf("got %s in %q, want the Belgian +3212345678", n.E164(), n.Country())
	}

	// A number valid in no country still takes the first that fits.
	n, err = phone.ParseLenient("12345678", "AU")
	if err != nil || n.Country() != "AU" {
		t.Errorf("got %v in %q, %v, want AU", n, n.Country(), err)
	}
}

func TestParseTypeFailsWithUnknown(t *testing.T) {
	if got, err := phone.ParseType("mobil"); err == nil || got != phone.Unknown {
		t.Errorf("ParseType(mobil) = %v, %v, want unknown and an error", got, err)
	}
	if got, err := phone.ParseType("MOBILE"); err != nil || got != phone.Mobile {
		t.Errorf("ParseType(MOBILE) = %v, %v", got, err)
	}
}

func TestTheViewFunctionFormatsARawNumberPointer(t *testing.T) {
	app := newApp(t, phone.New())

	res := app.Get("/show-raw").AssertOK()
	if body := strings.TrimSpace(res.Body); body != "&#43;32470123456|" {
		t.Errorf("got %q, want the pointer's number and nothing for nil", body)
	}
}
