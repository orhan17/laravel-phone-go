package phone_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/nyaruka/phonenumbers/v2"

	phone "github.com/orhan17/laravel-phone-go"
)

func mustParse(t *testing.T, number string, countries ...string) phone.Number {
	t.Helper()

	n, err := phone.Parse(number, countries...)
	if err != nil {
		t.Fatalf("Parse(%q, %q): %v", number, countries, err)
	}

	return n
}

func TestParseKeepsTheRawNumber(t *testing.T) {
	n := mustParse(t, "012 34 56 78", "BE")
	if n.Raw() != "012 34 56 78" {
		t.Errorf("Raw() = %q", n.Raw())
	}
}

func TestParseFailsWithoutACountryForANationalNumber(t *testing.T) {
	for _, c := range []struct {
		number    string
		countries []string
	}{
		{"012345678", nil},
		{"012345678", []string{"NL"}},
		{"012345678", []string{"NL", "FR"}},
		{"45678", []string{"BE"}},
		{"foo", nil},
		{"", nil},
	} {
		if n, err := phone.Parse(c.number, c.countries...); !errors.Is(err, phone.ErrUnparsable) || !n.IsZero() {
			t.Errorf("Parse(%q, %q) = %v, %v, want ErrUnparsable", c.number, c.countries, n, err)
		}
	}
}

func TestIsValid(t *testing.T) {
	for _, c := range []struct {
		number    string
		countries []string
		valid     bool
	}{
		{"+3212345678", nil, true},
		{"012345678", []string{"BE"}, true},
		{"012345678", []string{"NL", "BE", "FR"}, true},
		{"+3212345678", []string{"US"}, true},
		{"+321234", nil, false},
		{"+12345678901234", nil, false},
	} {
		if got := mustParse(t, c.number, c.countries...).IsValid(); got != c.valid {
			t.Errorf("Parse(%q, %q).IsValid() = %v, want %v", c.number, c.countries, got, c.valid)
		}
	}

	if (phone.Number{}).IsValid() {
		t.Error("the zero Number is valid")
	}
}

func TestCountry(t *testing.T) {
	for _, c := range []struct {
		number    string
		countries []string
		want      string
	}{
		{"+3212345678", nil, "BE"},
		{"+3212345678", []string{"US"}, "BE"},
		{"012345678", []string{"NL", "BE", "FR"}, "BE"},
		{"012345678", []string{"be"}, "BE"},
		{"012345678", []string{"BE", "foo", "", "AQ"}, "BE"},
		{"012345678", []string{"AQ", "BE"}, "BE"},
		{"+247501234", nil, "AC"},
		{"+80012345678", nil, "001"},
		{"+12345678901234", nil, ""},
		{"BE+3212345678", nil, "BE"},
		// libphonenumber files these under the main region of their
		// calling code, as the PHP package reports them.
		{"412 34 567", []string{"SJ"}, "NO"},
		{"312 345 6789", []string{"VA"}, "IT"},
		{"79 12 34 56", []string{"SJ"}, "SJ"},
		{"US+3212345678", nil, "BE"},
	} {
		if got := mustParse(t, c.number, c.countries...).Country(); got != c.want {
			t.Errorf("Parse(%q, %q).Country() = %q, want %q", c.number, c.countries, got, c.want)
		}
	}
}

func TestIsOfCountry(t *testing.T) {
	national := mustParse(t, "012345678", "BE")
	international := mustParse(t, "+3212345678")

	for _, c := range []struct {
		name      string
		number    phone.Number
		countries []string
		want      bool
	}{
		{"national, its country", national, []string{"BE"}, true},
		{"national, its country in lowercase", national, []string{"be"}, true},
		{"national, among others", national, []string{"NL", "BE"}, true},
		{"national, another country", national, []string{"US"}, false},
		{"national, no countries", national, nil, false},
		{"international, its country", international, []string{"BE"}, true},
		{"international, another country", international, []string{"US"}, false},
		{"zero", phone.Number{}, []string{"BE"}, false},
		{"Ascension Island", mustParse(t, "+247501234"), []string{"AC"}, true},
		{"Ascension Island isn't US", mustParse(t, "+247501234"), []string{"US"}, false},
	} {
		if got := c.number.IsOfCountry(c.countries...); got != c.want {
			t.Errorf("%s: IsOfCountry(%q) = %v, want %v", c.name, c.countries, got, c.want)
		}
	}
}

func TestIsOfCountryChecksTheGivenCountriesAfresh(t *testing.T) {
	// 12345678 has a possible length in Australia and in Germany, so a
	// lenient number found in AU is of DE too, as in the PHP package.
	n, err := phone.ParseLenient("12345678", "AU")
	if err != nil {
		t.Fatal(err)
	}
	if !n.IsOfCountry("DE") || n.IsOfCountry("US") {
		t.Errorf("IsOfCountry: DE %v, US %v", n.IsOfCountry("DE"), n.IsOfCountry("US"))
	}
}

func TestType(t *testing.T) {
	if got := mustParse(t, "012345678", "BE").Type(); got != phone.FixedLine {
		t.Errorf("fixed line Type() = %v", got)
	}
	if got := mustParse(t, "0470123456", "BE").Type(); got != phone.Mobile {
		t.Errorf("mobile Type() = %v", got)
	}
	if got := (phone.Number{}).Type(); got != phone.Unknown {
		t.Errorf("zero Type() = %v", got)
	}
}

func TestIsOfType(t *testing.T) {
	fixed := mustParse(t, "012345678", "BE")
	mobile := mustParse(t, "0470123456", "BE")
	unsure := mustParse(t, "8590332334", "IN")
	tollFree := mustParse(t, "+18002530000")

	for _, c := range []struct {
		name   string
		number phone.Number
		types  []phone.Type
		want   bool
	}{
		{"fixed is fixed", fixed, []phone.Type{phone.FixedLine}, true},
		{"fixed isn't mobile", fixed, []phone.Type{phone.Mobile}, false},
		{"mobile is mobile", mobile, []phone.Type{phone.Mobile}, true},
		{"mobile isn't fixed", mobile, []phone.Type{phone.FixedLine}, false},
		{"mobile among others", mobile, []phone.Type{phone.TollFree, phone.Mobile}, true},
		{"no types", mobile, nil, false},
		{"unsure is fixed", unsure, []phone.Type{phone.FixedLine}, true},
		{"unsure is mobile", unsure, []phone.Type{phone.Mobile}, true},
		{"unsure is unsure", unsure, []phone.Type{phone.FixedLineOrMobile}, true},
		{"unsure isn't toll free", unsure, []phone.Type{phone.TollFree}, false},
		{"toll free isn't fixed or mobile", tollFree, []phone.Type{phone.FixedLine, phone.Mobile}, false},
		{"zero", phone.Number{}, []phone.Type{phone.Unknown}, false},
	} {
		if got := c.number.IsOfType(c.types...); got != c.want {
			t.Errorf("%s: IsOfType(%v) = %v, want %v", c.name, c.types, got, c.want)
		}
	}
}

func TestFormats(t *testing.T) {
	n := mustParse(t, "012/34.56.78", "BE")

	for _, c := range []struct {
		name, got, want string
	}{
		{"E164", n.E164(), "+3212345678"},
		{"International", n.International(), "+32 12 34 56 78"},
		{"National", n.National(), "012 34 56 78"},
		{"RFC3966", n.RFC3966(), "tel:+32-12-34-56-78"},
		{"Format(National)", n.Format(phone.National), "012 34 56 78"},
		{"String", n.String(), "+3212345678"},
		{"zero", phone.Number{}.E164(), ""},
		{"prefixed", mustParse(t, "US+3212345678").National(), "012 34 56 78"},
	} {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", c.name, c.got, c.want)
		}
	}
}

func TestFormatForCountry(t *testing.T) {
	n := mustParse(t, "+3212345678")
	for country, want := range map[string]string{"BE": "012 34 56 78", "NL": "00 32 12 34 56 78", "us": "011 32 12 34 56 78"} {
		got, err := n.FormatForCountry(country)
		if err != nil || got != want {
			t.Errorf("FormatForCountry(%q) = %q, %v, want %q", country, got, err, want)
		}
	}

	if _, err := n.FormatForCountry("foo"); !errors.Is(err, phone.ErrInvalidCountry) {
		t.Errorf("FormatForCountry(foo) error = %v", err)
	}
	if got, err := (phone.Number{}).FormatForCountry("BE"); got != "" || err != nil {
		t.Errorf("zero FormatForCountry = %q, %v", got, err)
	}
}

func TestFormatForMobileDialingInCountry(t *testing.T) {
	n := mustParse(t, "012 34 56 78", "BE")
	for _, c := range []struct {
		country    string
		formatting bool
		want       string
	}{
		{"BE", false, "012345678"},
		{"be", true, "012 34 56 78"},
		{"NL", false, "+3212345678"},
		{"US", true, "+32 12 34 56 78"},
	} {
		got, err := n.FormatForMobileDialingInCountry(c.country, c.formatting)
		if err != nil || got != c.want {
			t.Errorf("FormatForMobileDialingInCountry(%q, %v) = %q, %v, want %q", c.country, c.formatting, got, err, c.want)
		}
	}

	if _, err := n.FormatForMobileDialingInCountry("foo", false); !errors.Is(err, phone.ErrInvalidCountry) {
		t.Errorf("FormatForMobileDialingInCountry(foo) error = %v", err)
	}
	if got, err := (phone.Number{}).FormatForMobileDialingInCountry("BE", false); got != "" || err != nil {
		t.Errorf("zero FormatForMobileDialingInCountry = %q, %v", got, err)
	}
}

func TestEquals(t *testing.T) {
	n := mustParse(t, "012345678", "AQ", "BE")

	if !n.Equals(mustParse(t, "012345678", "BE")) || n.Equals(mustParse(t, "012345679", "BE")) {
		t.Error("Equals compares wrong")
	}
	if n.Equals(phone.Number{}) || (phone.Number{}).Equals(n) || (phone.Number{}).Equals(phone.Number{}) {
		t.Error("the zero Number equals a number")
	}

	for _, c := range []struct {
		number    string
		countries []string
		want      bool
	}{
		{"012/34.56.78", []string{"BE"}, true},
		{"012345678", []string{"BE", "NL"}, true},
		{"+32 12 34 56 78", nil, true},
		{"012345679", []string{"BE"}, false},
		{"+3212345679", nil, false},
		{"1234", nil, false},
		{"012345678", []string{"NL"}, false},
	} {
		if got := n.EqualsString(c.number, c.countries...); got != c.want {
			t.Errorf("EqualsString(%q, %q) = %v, want %v", c.number, c.countries, got, c.want)
		}
	}
}

func TestParseLenient(t *testing.T) {
	if _, err := phone.Parse("12345678", "AU"); err == nil {
		t.Error("Parse found AU for a number that isn't valid there")
	}

	n, err := phone.ParseLenient("12345678", "au")
	if err != nil {
		t.Fatal(err)
	}
	if n.Country() != "AU" || !n.IsValid() || !n.IsOfCountry("AU") {
		t.Errorf("lenient: country %q, valid %v, of AU %v", n.Country(), n.IsValid(), n.IsOfCountry("AU"))
	}
	if n.EqualsString("12345678", "AU") {
		t.Error("EqualsString parses leniently")
	}

	strict := mustParse(t, "+49(0)12-44 614038")
	lenient, err := phone.ParseLenient("+49(0)12-44 614038")
	if err != nil {
		t.Fatal(err)
	}
	if strict.IsValid() || !lenient.IsValid() {
		t.Errorf("IsValid: strict %v, lenient %v", strict.IsValid(), lenient.IsValid())
	}

	if _, err := phone.ParseLenient("1", "AU"); err == nil {
		t.Error("ParseLenient read 1")
	}
	if _, err := phone.ParseLenient("012345678", "XX", "BE"); err != nil {
		t.Errorf("ParseLenient skipped no unknown country: %v", err)
	}
}

func TestPhoneNumberIsACopy(t *testing.T) {
	n := mustParse(t, "+3212345678")
	lib := n.PhoneNumber()
	if phonenumbers.Format(lib, phonenumbers.E164) != "+3212345678" {
		t.Fatalf("PhoneNumber() = %v", lib)
	}
	*lib.CountryCode = 31
	if n.E164() != "+3212345678" {
		t.Error("changing PhoneNumber() changed the Number")
	}
	if (phone.Number{}).PhoneNumber() != nil {
		t.Error("the zero Number has a PhoneNumber")
	}
}

func TestJSON(t *testing.T) {
	type contact struct {
		Phone    phone.Number  `json:"phone"`
		Fax      *phone.Number `json:"fax"`
		Landline phone.Number  `json:"landline"`
	}

	data, err := json.Marshal(contact{Phone: mustParse(t, "012 34 56 78", "BE")})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"phone":"+3212345678","fax":null,"landline":null}` {
		t.Errorf("Marshal = %s", data)
	}

	var back contact
	if err := json.Unmarshal([]byte(`{"phone":"+32 12 34 56 78","fax":"+3212345679","landline":""}`), &back); err != nil {
		t.Fatal(err)
	}
	if back.Phone.E164() != "+3212345678" || back.Phone.Country() != "BE" || back.Fax.E164() != "+3212345679" || !back.Landline.IsZero() {
		t.Errorf("Unmarshal = %+v", back)
	}

	back.Phone = mustParse(t, "+3212345678")
	if err := json.Unmarshal([]byte(`{"phone":null}`), &back); err != nil || !back.Phone.IsZero() {
		t.Errorf("null = %v, %v", back.Phone, err)
	}

	for _, bad := range []string{`{"phone":"012345678"}`, `{"phone":"+12345678901234"}`, `{"phone":3212345678}`} {
		if err := json.Unmarshal([]byte(bad), &back); err == nil {
			t.Errorf("Unmarshal(%s) passed", bad)
		}
	}
}

func TestScanAndValue(t *testing.T) {
	var n phone.Number
	for _, src := range []any{"+32 12 34 56 78", []byte("+3212345678")} {
		n = phone.Number{}
		if err := n.Scan(src); err != nil || n.E164() != "+3212345678" {
			t.Errorf("Scan(%v) = %v, %v", src, n, err)
		}
	}

	value, err := n.Value()
	if err != nil || value != "+3212345678" {
		t.Errorf("Value() = %v, %v", value, err)
	}

	for _, src := range []any{nil, ""} {
		n = mustParse(t, "+3212345678")
		if err := n.Scan(src); err != nil || !n.IsZero() {
			t.Errorf("Scan(%v) = %v, %v", src, n, err)
		}
	}
	if value, err := n.Value(); value != nil || err != nil {
		t.Errorf("zero Value() = %v, %v", value, err)
	}

	for _, src := range []any{"012 34 56 78", "+12345678901234", 42} {
		if err := n.Scan(src); err == nil {
			t.Errorf("Scan(%v) passed", src)
		}
	}
}

func TestParseTypeAndFormat(t *testing.T) {
	for name, want := range map[string]phone.Type{"mobile": phone.Mobile, "FIXED_LINE": phone.FixedLine, "Fixed_Line_Or_Mobile": phone.FixedLineOrMobile, "voip": phone.VoIP, "uan": phone.UAN} {
		if got, err := phone.ParseType(name); err != nil || got != want {
			t.Errorf("ParseType(%q) = %v, %v", name, got, err)
		}
	}
	if _, err := phone.ParseType("foo"); err == nil {
		t.Error("ParseType(foo) passed")
	}
	if phone.Mobile.String() != "mobile" || phone.PersonalNumber.String() != "personal_number" || phone.Type(99).String() != "Type(99)" {
		t.Error("Type.String")
	}

	for name, want := range map[string]phone.Format{"national": phone.National, "E164": phone.E164, "International": phone.International, "rfc3966": phone.RFC3966} {
		if got, err := phone.ParseFormat(name); err != nil || got != want {
			t.Errorf("ParseFormat(%q) = %v, %v", name, got, err)
		}
	}
	if _, err := phone.ParseFormat("foo"); err == nil {
		t.Error("ParseFormat(foo) passed")
	}
	if phone.RFC3966.String() != "rfc3966" || phone.Format(9).String() != "Format(9)" {
		t.Error("Format.String")
	}
}

func TestValidCountry(t *testing.T) {
	for country, want := range map[string]bool{"BE": true, "be": true, "AC": true, "AQ": false, "foo": false, "": false, "001": false} {
		if got := phone.ValidCountry(country); got != want {
			t.Errorf("ValidCountry(%q) = %v", country, got)
		}
	}
}

func TestRawNumber(t *testing.T) {
	n, err := phone.RawNumber{Number: "012 34 56 78", Country: "be"}.Parse()
	if err != nil || n.E164() != "+3212345678" || n.Raw() != "012 34 56 78" {
		t.Errorf("Parse() = %v, %v", n, err)
	}
	if n, err := (phone.RawNumber{Number: "012 34 56 78"}).Parse("NL", "BE"); err != nil || n.Country() != "BE" {
		t.Errorf("Parse(NL, BE) = %v, %v", n, err)
	}
	if _, err := (phone.RawNumber{Number: "012 34 56 78"}).Parse(); !errors.Is(err, phone.ErrUnparsable) {
		t.Errorf("Parse() without country = %v", err)
	}
}
