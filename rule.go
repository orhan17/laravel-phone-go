package phone

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"

	"go.laravel.com/validation"
)

// DefaultMessage is the rule's error message unless [Config.Message] or
// [Rule.Message] replaces it.
const DefaultMessage = "The :attribute field must be a valid number."

// ErrTypeAndNotType is the error a [Rule] returns when it has both allowed
// and blocked types.
var ErrTypeAndNotType = errors.New("phone: a rule can't use Type and NotType together")

// Rule is the validation rule for phone numbers. Its zero value passes a
// number that is valid in international format, or in the national format of
// the country in the field named like the phone field with "_country"
// appended, or of [Config.DefaultCountries]:
//
//	rule.Field(&f.Phone, rule.Required, phone.Rule{}.Country("BE", "NL").Mobile())
//
// Each method returns a changed copy, so a Rule may be shared.
type Rule struct {
	countries     []string
	countryField  string
	countryPtr    any
	types         []Type
	notTypes      []Type
	lenient       bool
	international bool
	message       string
}

// Country adds countries, ISO 3166-1 alpha-2 codes in any case, that the
// number must belong to. They replace [Config.DefaultCountries].
func (r Rule) Country(countries ...string) Rule {
	r.countries = slices.Concat(r.countries, countries)

	return r
}

// CountryField takes the number's country from another field, in place of
// the field named like the phone field with "_country" appended: a pointer
// to a field of the form, such as &f.Country, or its name relative to the
// form, such as "address.country". The country field's country is tried
// before the rule's other countries.
func (r Rule) CountryField(field any) Rule {
	if name, ok := field.(string); ok {
		r.countryField, r.countryPtr = name, nil
	} else {
		r.countryField, r.countryPtr = "", field
	}

	return r
}

// Type allows only numbers of types, such as [Mobile].
func (r Rule) Type(types ...Type) Rule {
	r.types = slices.Concat(r.types, types)

	return r
}

// NotType rejects numbers of types, such as [Mobile].
func (r Rule) NotType(types ...Type) Rule {
	r.notTypes = slices.Concat(r.notTypes, types)

	return r
}

// Mobile allows only mobile numbers.
func (r Rule) Mobile() Rule {
	return r.Type(Mobile)
}

// FixedLine allows only fixed line numbers.
func (r Rule) FixedLine() Rule {
	return r.Type(FixedLine)
}

// Lenient checks only the length of numbers, not the patterns of each
// country's numbers.
func (r Rule) Lenient() Rule {
	r.lenient = true

	return r
}

// International also passes a valid number of any country in international
// format, beside the national numbers of the rule's countries.
func (r Rule) International() Rule {
	r.international = true

	return r
}

// Message replaces the rule's error message. It may use :attribute for the
// field's label.
func (r Rule) Message(text string) Rule {
	r.message = text

	return r
}

// ResolveField turns the pointer given to [Rule.CountryField] into the
// field's name. validation.For calls it.
func (r Rule) ResolveField(resolve func(ptr any) string) validation.Rule {
	if r.countryPtr != nil {
		r.countryField, r.countryPtr = resolve(r.countryPtr), nil
	}

	return r
}

// Validate checks the field's value.
func (r Rule) Validate(ctx context.Context, field validation.Field) error {
	if len(r.types) > 0 && len(r.notTypes) > 0 {
		return ErrTypeAndNotType
	}
	if r.countryPtr != nil {
		return errors.New("phone: a Rule with CountryField(&field) must be used inside validation.For")
	}

	countries := r.countriesFor(ctx, field.Other(cmp.Or(r.countryField, field.Name()+"_country")).String())
	if r.passes(field.String(), countries) {
		return nil
	}

	return &validation.Failure{Rule: "phone", Message: cmp.Or(r.message, settings(ctx).Message, DefaultMessage)}
}

// Parse parses a number the rule passed, with the same countries and
// leniency: country is the value of the rule's country field, or "". Use it
// in the handler after validation, so a number the rule passed through the
// default countries or Lenient parses the same way:
//
//	number, err := phoneRule.Parse(r, form.Phone, form.PhoneCountry)
func (r Rule) Parse(ctx context.Context, number, country string) (Number, error) {
	return parse(number, r.countriesFor(ctx, country), r.lenient)
}

// countriesFor returns the countries a number is checked against: the
// country field's value first, then the rule's countries or the default
// ones. With countries of its own, the rule takes the field's value only
// when it is one of them, so a request can't add a country.
func (r Rule) countriesFor(ctx context.Context, country string) []string {
	countries := r.countries
	if len(countries) == 0 {
		countries = settings(ctx).DefaultCountries
	}
	ours := len(r.countries) == 0 || slices.ContainsFunc(r.countries, func(c string) bool { return strings.EqualFold(c, country) })
	if country != "" && ours {
		countries = slices.Concat([]string{country}, countries)
	}

	return countries
}

func (r Rule) passes(value string, countries []string) bool {
	number, err := parse(value, countries, r.lenient)
	if err != nil {
		return false
	}
	if !r.international && len(countries) > 0 && !number.IsOfCountry(countries...) {
		return false
	}
	if len(r.types) > 0 && !number.IsOfType(r.types...) {
		return false
	}
	if len(r.notTypes) > 0 && number.IsOfType(r.notTypes...) {
		return false
	}

	return number.IsValid()
}
