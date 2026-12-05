package phone_test

import (
	"context"
	"errors"
	"net/url"
	"testing"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	phone "github.com/orhan17/laravel-phone-go"
)

type ruleCase struct {
	name string
	rule phone.Rule
	data map[string]any
	pass bool
}

func runRuleCases(t *testing.T, app *testApp, cases []ruleCase) {
	t.Helper()

	for _, c := range cases {
		if got := app.validates(t, c.rule, c.data); got != c.pass {
			t.Errorf("%s: %v passes = %v, want %v", c.name, c.data, got, c.pass)
		}
	}
}

func number(phoneNumber string, more ...string) map[string]any {
	data := map[string]any{"phone": phoneNumber}
	for i := 0; i+1 < len(more); i += 2 {
		data[more[i]] = more[i+1]
	}

	return data
}

func TestRuleWithoutCountries(t *testing.T) {
	runRuleCases(t, newApp(t, nil), []ruleCase{
		{"international", phone.Rule{}, number("+3212345678"), true},
		{"with 00", phone.Rule{}, number("003212345678"), false},
		{"too short", phone.Rule{}, number("+321234"), false},
		{"national", phone.Rule{}, number("012345678"), false},
		{"not a number", phone.Rule{}, number("1"), false},
		{"Ascension Island", phone.Rule{}.Country("AC"), number("+247501234"), true},
	})
}

func TestRuleWithCountries(t *testing.T) {
	runRuleCases(t, newApp(t, nil), []ruleCase{
		{"its country", phone.Rule{}.Country("BE"), number("012345678"), true},
		{"among others", phone.Rule{}.Country("NL", "BE", "US"), number("012345678"), true},
		{"chained", phone.Rule{}.Country("NL").Country("BE"), number("012345678"), true},
		{"chained, first", phone.Rule{}.Country("BE").Country("NL"), number("012345678"), true},
		{"another country", phone.Rule{}.Country("NL"), number("012345678"), false},
		{"other countries", phone.Rule{}.Country("DE", "NL", "US"), number("012345678"), false},
		{"lowercase", phone.Rule{}.Country("bE"), number("012345678"), true},
		{"international of another country", phone.Rule{}.Country("NL"), number("+3212345678"), false},
		{"international of its country", phone.Rule{}.Country("BE"), number("+3212345678"), true},
		{"unknown country only", phone.Rule{}.Country("XX"), number("+3212345678"), false},
	})
}

func TestRuleWithCountryField(t *testing.T) {
	runRuleCases(t, newApp(t, nil), []ruleCase{
		{"implicit field", phone.Rule{}, number("012345678", "phone_country", "BE"), true},
		{"implicit field, other country", phone.Rule{}, number("012345678", "phone_country", "NL"), false},
		{"implicit field, any case", phone.Rule{}, number("012345678", "phone_country", "Be"), true},
		{"implicit field, empty", phone.Rule{}, number("+3212345678", "phone_country", ""), true},
		{"custom field", phone.Rule{}.CountryField("some_country"), number("012345678", "some_country", "BE"), true},
		{"custom field, other country", phone.Rule{}.CountryField("some_country"), number("012345678", "some_country", "NL"), false},
		{"custom field by pointer", phone.Rule{}.CountryField(new(string)).CountryField("some_country"), number("012345678", "some_country", "BE"), true},
		{"custom over implicit", phone.Rule{}.CountryField("some_country"), number("012345678", "phone_country", "NL", "some_country", "BE"), true},
		{"custom over implicit, wrong", phone.Rule{}.CountryField("some_country"), number("012345678", "phone_country", "BE", "some_country", "NL"), false},
		// With countries of its own, the rule takes the field's country only
		// when it is one of them.
		{"field outside the countries", phone.Rule{}.Country("NL"), number("012345678", "phone_country", "BE"), false},
		{"field among the countries", phone.Rule{}.Country("NL", "BE"), number("012345678", "phone_country", "BE"), true},
		{"countries and field", phone.Rule{}.Country("BE"), number("012345678", "phone_country", "NL"), true},
		// 0470 12 34 56 has a possible length in BE and NL but is a mobile
		// number only in BE, so the field's country must be tried first.
		{"field before countries", phone.Rule{}.Lenient().Mobile().Country("NL", "BE"), number("0470123456", "phone_country", "BE"), true},
		{"custom field and countries", phone.Rule{}.Country("NL", "BE").CountryField("some_country"), number("012345678", "some_country", "BE"), true},
		{"custom field outside the countries", phone.Rule{}.Country("NL").CountryField("some_country"), number("012345678", "some_country", "BE"), false},
		{"hijacking the type", phone.Rule{}.Type(phone.FixedLine).Country("BE"), number("0470123456", "phone_country", "mobile"), false},
		{"unknown country in the field", phone.Rule{}, number("+3212345678", "phone_country", "XX"), false},
	})
}

// countryByPointer names its country field by pointer.
type countryByPointer struct {
	Phone   string `json:"phone"`
	Country string `json:"country"`
}

func (f *countryByPointer) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Phone, phone.Rule{}.CountryField(&f.Country).Message("Wrong :attribute.")))
}

func TestRuleCountryFieldByPointer(t *testing.T) {
	ctx := context.Background()

	failed, err := validation.Validate(ctx, &countryByPointer{Phone: "012345678", Country: "BE"})
	if err != nil || len(failed) != 0 {
		t.Errorf("BE: %v, %v", failed, err)
	}

	failed, err = validation.Validate(ctx, &countryByPointer{Phone: "012345678", Country: "NL"})
	if err != nil || len(failed.Messages("phone")) != 1 || failed.Messages("phone")[0] != "Wrong phone." {
		t.Errorf("NL: %v, %v", failed, err)
	}
}

func TestRuleCountryFieldByPointerOutsideFor(t *testing.T) {
	f := countryByPointer{Phone: "012345678", Country: "BE"}
	_, err := validation.Validate(context.Background(), &f, rule.Field(&f.Phone, rule.Func(func(ctx context.Context, field validation.Field) error {
		return phone.Rule{}.CountryField(&f.Country).Validate(ctx, field)
	})))
	if err == nil {
		t.Error("a pointer that validation.For didn't resolve passed")
	}
}

func TestRuleDefaultCountries(t *testing.T) {
	be := newApp(t, phone.New(func(cfg *phone.Config) { cfg.DefaultCountries = []string{"be"} }))
	runRuleCases(t, be, []ruleCase{
		{"default", phone.Rule{}, number("012345678"), true},
		{"explicit over default", phone.Rule{}.Country("NL"), number("012345678"), false},
		{"field and default", phone.Rule{}, number("012345678", "phone_country", "NL"), true},
		{"international of another country", phone.Rule{}, number("+31201234567"), false},
		{"international mode", phone.Rule{}.International(), number("+31201234567"), true},
	})

	nl := newApp(t, phone.New(), laraveltestEnv("PHONE_DEFAULT_COUNTRIES", "NL"))
	runRuleCases(t, nl, []ruleCase{
		{"default", phone.Rule{}, number("012345678"), false},
		{"explicit over default", phone.Rule{}.Country("BE"), number("012345678"), true},
		{"field and default", phone.Rule{}, number("012345678", "phone_country", "BE"), true},
	})
}

func TestRuleInternational(t *testing.T) {
	runRuleCases(t, newApp(t, nil), []ruleCase{
		{"no countries", phone.Rule{}.International(), number("+3212345678"), true},
		{"international of another country", phone.Rule{}.Country("NL").International(), number("+3212345678"), true},
		{"national of another country", phone.Rule{}.Country("NL").International(), number("012345678"), false},
		{"national of its country", phone.Rule{}.Country("BE").International(), number("012345678"), true},
		{"not parsable", phone.Rule{}.International(), number("+12345678901234"), false},
		{"invalid international", phone.Rule{}.Country("NL").International(), number("+321234"), false},
	})
}

func TestRuleLenient(t *testing.T) {
	runRuleCases(t, newApp(t, nil), []ruleCase{
		{"strict national", phone.Rule{}.Country("AU"), number("12345678"), false},
		{"lenient national", phone.Rule{}.Country("AU").Lenient(), number("12345678"), true},
		{"strict international", phone.Rule{}, number("+49(0)12-44 614038"), false},
		{"lenient international", phone.Rule{}.Lenient(), number("+49(0)12-44 614038"), true},
		{"lenient too short", phone.Rule{}.Lenient(), number("+321"), false},
	})
}

func TestRuleTypes(t *testing.T) {
	runRuleCases(t, newApp(t, nil), []ruleCase{
		{"mobile", phone.Rule{}.Mobile(), number("+32470123456"), true},
		{"fixed is not mobile", phone.Rule{}.Type(phone.Mobile), number("+3212345678"), false},
		{"fixed line", phone.Rule{}.FixedLine(), number("+3212345678"), true},
		{"mobile is not fixed", phone.Rule{}.FixedLine(), number("+32470123456"), false},
		{"mobile, country", phone.Rule{}.Mobile().Country("BE"), number("0470123456"), true},
		{"fixed, country", phone.Rule{}.Mobile().Country("BE"), number("012345678"), false},
		{"mobile, other country", phone.Rule{}.Mobile().Country("NL"), number("0470123456"), false},
		{"mobile, field", phone.Rule{}.Mobile(), number("0470123456", "phone_country", "BE"), true},
		{"fixed, field", phone.Rule{}.Mobile(), number("012345678", "phone_country", "BE"), false},
		{"mobile, other field", phone.Rule{}.Mobile(), number("0470123456", "phone_country", "NL"), false},
		{"mobile, custom field", phone.Rule{}.Mobile().CountryField("some_country"), number("0470123456", "some_country", "BE"), true},
		{"either type", phone.Rule{}.Type(phone.TollFree).Mobile(), number("+32470123456"), true},
		{"unsure type", phone.Rule{}.Mobile().Country("IN"), number("8590332334"), true},
		{"unparsable", phone.Rule{}.Mobile(), number("1"), false},
	})
}

func TestRuleBlockedTypes(t *testing.T) {
	runRuleCases(t, newApp(t, nil), []ruleCase{
		{"mobile", phone.Rule{}.NotType(phone.Mobile), number("+32470123456"), false},
		{"fixed", phone.Rule{}.NotType(phone.Mobile), number("+3212345678"), true},
		{"mobile, country", phone.Rule{}.NotType(phone.Mobile).Country("BE"), number("0470123456"), false},
		{"fixed, country", phone.Rule{}.NotType(phone.Mobile).Country("BE"), number("012345678"), true},
		{"mobile, other country", phone.Rule{}.NotType(phone.Mobile).Country("US"), number("0470123456"), false},
		{"mobile, field", phone.Rule{}.NotType(phone.Mobile), number("0470123456", "phone_country", "BE"), false},
		{"fixed, field", phone.Rule{}.NotType(phone.Mobile), number("012345678", "phone_country", "BE"), true},
		{"several", phone.Rule{}.NotType(phone.TollFree).NotType(phone.Mobile), number("+32470123456"), false},
		{"invalid", phone.Rule{}.NotType(phone.Mobile), number("+321234"), false},
	})
}

func TestRuleRefusesTypeAndNotType(t *testing.T) {
	app := newApp(t, nil)
	app.rule = phone.Rule{}.FixedLine().NotType(phone.Mobile)
	app.PostJSON("/api/check", number("+3212345678")).AssertInternalServerError().AssertError(phone.ErrTypeAndNotType)
}

func TestRuleSkipsAMissingNumber(t *testing.T) {
	app := newApp(t, nil)
	if !app.validates(t, phone.Rule{}.Country("BE"), map[string]any{"phone": nil}) || !app.validates(t, phone.Rule{}, map[string]any{}) {
		t.Error("the rule checked a missing number")
	}
}

func TestRuleMessages(t *testing.T) {
	app := newApp(t, nil)
	app.rule = phone.Rule{}
	app.PostJSON("/api/check", number("012")).AssertInvalidMessage("phone", "The phone field must be a valid number.")
	app.rule = phone.Rule{}.Message("Check your :attribute.")
	app.PostJSON("/api/check", number("012")).AssertInvalidMessage("phone", "Check your phone.")

	configured := newApp(t, phone.New(func(cfg *phone.Config) { cfg.Message = "Not a phone." }))
	configured.PostJSON("/api/check", number("012")).AssertInvalidMessage("phone", "Not a phone.")
	configured.rule = phone.Rule{}.Message("Mine.")
	configured.PostJSON("/api/check", number("012")).AssertInvalidMessage("phone", "Mine.")

	cleared := newApp(t, phone.New(func(cfg *phone.Config) { cfg.Message = "" }))
	cleared.PostJSON("/api/check", number("012")).AssertInvalidMessage("phone", "The phone field must be a valid number.")
}

func TestRuleCopiesOnChange(t *testing.T) {
	base := phone.Rule{}.Country("NL")
	be := base.Country("BE")
	us := base.Country("US")
	mobile := base.Mobile()
	fixed := base.FixedLine()

	runRuleCases(t, newApp(t, nil), []ruleCase{
		{"BE", be, number("012345678"), true},
		{"US", us, number("012345678"), false},
		{"base", base, number("012345678"), false},
		{"mobile", mobile, number("+31612345678"), true},
		{"fixed", fixed, number("+31612345678"), false},
	})
}

func TestRuleOnListItems(t *testing.T) {
	app := newApp(t, nil)

	app.rule = phone.Rule{}.Country("BE")
	app.PostJSON("/api/list", map[string]any{"phones": []string{"012345678", "0470123456"}}).AssertOK()
	app.rule = phone.Rule{}.Country("US")
	app.PostJSON("/api/list", map[string]any{"phones": []string{"012345678", "2015550123"}}).AssertInvalid("phones.0").AssertValid("phones.1")

	app.rule = phone.Rule{}
	app.PostJSON("/api/list", map[string]any{"phones": []string{"+3212345678"}}).AssertOK()

	app.rule = phone.Rule{}.CountryField("country")
	app.PostJSON("/api/list", map[string]any{"phones": []string{"012345678", "0470123456"}, "country": "BE"}).AssertOK()
	app.PostJSON("/api/list", map[string]any{"phones": []string{"012345678", "2015550123"}, "country": "US"}).AssertInvalid("phones.0").AssertValid("phones.1")
}

func TestRuleOnNestedStructs(t *testing.T) {
	app := newApp(t, nil)

	app.PostJSON("/api/list", map[string]any{"contacts": []map[string]any{
		{"phone": "012345678", "phone_country": "BE"},
		{"phone": "0470123456", "phone_country": "BE"},
	}}).AssertOK()

	app.PostJSON("/api/list", map[string]any{"contacts": []map[string]any{
		{"phone": "012345678", "phone_country": "US"},
		{"phone": "2015550123", "phone_country": "US"},
		{"phone": "012345678", "phone_country": "BE"},
	}}).AssertInvalid("contacts.0.phone").AssertValid("contacts.1.phone", "contacts.2.phone")
}

func TestRuleOnABrowserForm(t *testing.T) {
	app := newApp(t, nil)

	app.From("/sign-up").Post("/sign-up", url.Values{"phone": {"012 34 56 78"}, "phone_country": {"BE"}}).
		AssertRedirectBackWithErrors("phone").
		AssertSessionHasInput("phone", "012 34 56 78")
	app.AssertDatabaseEmpty("users")

	app.From("/sign-up").Post("/sign-up", url.Values{"phone": {"0470 12 34 56"}, "phone_country": {"BE"}}).
		AssertRedirect("/sign-up")
	app.AssertDatabaseHas("users", map[string]any{"phone": "+32470123456", "home_number": "0470 12 34 56", "home_country": "BE"})
}

func TestRuleWithoutAnApplication(t *testing.T) {
	f := phoneForm{Phone: "012345678", PhoneCountry: "BE"}
	failed, err := validation.Validate(context.Background(), &f, rule.Field(&f.Phone, phone.Rule{}))
	if err != nil || len(failed) != 0 {
		t.Errorf("BE: %v, %v", failed, err)
	}

	f.PhoneCountry = "NL"
	failed, err = validation.Validate(context.Background(), &f, rule.Field(&f.Phone, phone.Rule{}))
	if err != nil || failed.Messages("phone")[0] != "The phone field must be a valid number." {
		t.Errorf("NL: %v, %v", failed, err)
	}

	f = phoneForm{Phone: "+3212345678"}
	_, err = validation.Validate(context.Background(), &f, rule.Field(&f.Phone, phone.Rule{}.Mobile().NotType(phone.TollFree)))
	if !errors.Is(err, phone.ErrTypeAndNotType) {
		t.Errorf("Type and NotType: %v", err)
	}
}
