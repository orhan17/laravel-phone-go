package phone

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/nyaruka/phonenumbers/v2"
	"google.golang.org/protobuf/proto"
)

var (
	// ErrUnparsable is the error for text that can't be read as a phone
	// number, such as a national number without a country it belongs to.
	ErrUnparsable = errors.New("phone: the number can't be parsed")
	// ErrInvalidCountry is the error for a country code that libphonenumber
	// doesn't know.
	ErrInvalidCountry = errors.New("phone: unknown country")
)

// Number is a parsed phone number. Make one with [Parse] or [ParseLenient].
//
// Its zero value is no number: it writes NULL to the database and null to
// JSON. Compare numbers with [Number.Equals], not ==.
type Number struct {
	raw     string
	country string
	lenient bool
	number  *phonenumbers.PhoneNumber
}

// Parse reads number, in international format such as "+32 12 34 56 78", or
// in the national format of one of countries, such as "012 34 56 78" with
// "BE". An international number keeps its own country whatever countries
// say. Otherwise, its country comes from the first of countries the number
// is valid in. Countries are ISO 3166-1 alpha-2 codes in any case, and Parse
// skips those libphonenumber doesn't know.
//
// Parse returns an error wrapping [ErrUnparsable] when it can't read the
// number, such as a national number that isn't valid in any of countries.
// A number in international format comes back even when it doesn't exist,
// such as one that is too short for its country: check that with
// [Number.IsValid].
//
// An extension, such as "ext. 123", is kept in [Number.International] and
// [Number.National], but E.164, and so the database and JSON, leave it out.
func Parse(number string, countries ...string) (Number, error) {
	return parse(number, countries, false)
}

// ParseLenient is [Parse] that checks only the length of a national number
// to find its country, not the patterns of the country's numbers. The
// returned number's IsValid checks only the length too.
func ParseLenient(number string, countries ...string) (Number, error) {
	return parse(number, countries, true)
}

func parse(raw string, countries []string, lenient bool) (Number, error) {
	country := detectCountry(raw, countries, lenient)
	parsed, err := phonenumbers.Parse(raw, country)
	if err != nil {
		return Number{}, fmt.Errorf("%w: %w", ErrUnparsable, err)
	}

	return Number{raw: raw, country: country, lenient: lenient, number: parsed}, nil
}

// detectCountry returns the country of an international number, or else the
// first of countries that the national number belongs to, or "".
func detectCountry(raw string, countries []string, lenient bool) string {
	if parsed, err := phonenumbers.Parse(raw, ""); err == nil {
		return phonenumbers.GetRegionCodeForNumber(parsed)
	}

	// Parse refuses the countries libphonenumber doesn't know. A lenient
	// number takes the first country it is valid in too, and only then the
	// first whose length fits.
	for _, country := range countries {
		country = strings.ToUpper(country)
		parsed, err := phonenumbers.Parse(raw, country)
		if err == nil && phonenumbers.IsValidNumberForRegion(parsed, country) {
			return phonenumbers.GetRegionCodeForNumber(parsed)
		}
	}
	if lenient {
		for _, country := range countries {
			country = strings.ToUpper(country)
			parsed, err := phonenumbers.Parse(raw, country)
			if err == nil && phonenumbers.IsPossibleNumber(parsed) {
				return country
			}
		}
	}

	return ""
}

// ValidCountry reports whether libphonenumber knows the country, an ISO
// 3166-1 alpha-2 code in any case such as "BE", or a code it adds such as
// "AC" for Ascension Island.
func ValidCountry(country string) bool {
	return phonenumbers.GetSupportedRegions()[strings.ToUpper(country)]
}

// IsZero reports whether n is no number, the zero Number.
func (n Number) IsZero() bool {
	return n.number == nil
}

// Raw returns the text that n was parsed from.
func (n Number) Raw() string {
	return n.raw
}

// Country returns n's country, such as "BE", "001" for a number of no
// country such as +800, or "" when it is unknown.
func (n Number) Country() string {
	return n.country
}

// IsOfCountry reports whether n belongs to one of countries. A national
// number is checked against countries afresh, so a number parsed for one
// country may also belong to another.
func (n Number) IsOfCountry(countries ...string) bool {
	if n.IsZero() {
		return false
	}
	country := detectCountry(n.raw, countries, n.lenient)
	if country == "" {
		return false
	}

	return slices.ContainsFunc(countries, func(c string) bool {
		return strings.EqualFold(c, country)
	})
}

// Type returns n's type, such as [Mobile], or [Unknown] when n doesn't match
// any of its country's patterns.
func (n Number) Type() Type {
	if n.IsZero() {
		return Unknown
	}

	return Type(phonenumbers.GetNumberType(n.number))
}

// IsOfType reports whether n is of one of types. In countries where mobile
// and fixed line numbers look the same, such as the United States, n is of
// type [FixedLineOrMobile], which matches [FixedLine] and [Mobile] too.
func (n Number) IsOfType(types ...Type) bool {
	if n.IsZero() {
		return false
	}
	typ := n.Type()
	if slices.Contains(types, typ) {
		return true
	}

	return typ == FixedLineOrMobile && (slices.Contains(types, FixedLine) || slices.Contains(types, Mobile))
}

// IsValid reports whether n matches the patterns of its country's numbers.
// For a number from [ParseLenient], it checks only the length.
func (n Number) IsValid() bool {
	if n.IsZero() {
		return false
	}
	if n.lenient {
		return phonenumbers.IsPossibleNumber(n.number)
	}

	return phonenumbers.IsValidNumber(n.number)
}

// Format writes n in the format, or "" for the zero Number.
func (n Number) Format(format Format) string {
	if n.IsZero() {
		return ""
	}

	return phonenumbers.Format(n.number, phonenumbers.PhoneNumberFormat(format))
}

// E164 writes n as +3212345678.
func (n Number) E164() string {
	return n.Format(E164)
}

// International writes n as +32 12 34 56 78.
func (n Number) International() string {
	return n.Format(International)
}

// National writes n as 012 34 56 78.
func (n Number) National() string {
	return n.Format(National)
}

// RFC3966 writes n as tel:+32-12-34-56-78.
func (n Number) RFC3966() string {
	return n.Format(RFC3966)
}

// FormatForCountry writes n the way it is dialed from the country, such as
// 012 34 56 78 from Belgium and 011 32 12 34 56 78 from the United States.
func (n Number) FormatForCountry(country string) (string, error) {
	if !ValidCountry(country) {
		return "", fmt.Errorf("%w: %q", ErrInvalidCountry, country)
	}
	if n.IsZero() {
		return "", nil
	}

	return phonenumbers.FormatOutOfCountryCallingNumber(n.number, strings.ToUpper(country)), nil
}

// FormatForMobileDialingInCountry writes n the way a mobile phone in the
// country dials it, such as 012345678 in Belgium and +3212345678 elsewhere.
// withFormatting keeps the spaces of the national or international format.
func (n Number) FormatForMobileDialingInCountry(country string, withFormatting bool) (string, error) {
	if !ValidCountry(country) {
		return "", fmt.Errorf("%w: %q", ErrInvalidCountry, country)
	}
	if n.IsZero() {
		return "", nil
	}

	return phonenumbers.FormatNumberForMobileDialing(n.number, strings.ToUpper(country), withFormatting), nil
}

// Equals reports whether n and other are the same number, written alike in
// E.164. The zero Number equals no number.
func (n Number) Equals(other Number) bool {
	return !n.IsZero() && n.E164() == other.E164()
}

// EqualsString reports whether n is the number that [Parse] reads from
// number and countries. It is false when number can't be parsed.
func (n Number) EqualsString(number string, countries ...string) bool {
	other, err := Parse(number, countries...)

	return err == nil && n.Equals(other)
}

// PhoneNumber returns a copy of n as libphonenumber's type, for functions of
// github.com/nyaruka/phonenumbers/v2 that this package doesn't wrap, or nil
// for the zero Number.
func (n Number) PhoneNumber() *phonenumbers.PhoneNumber {
	if n.IsZero() {
		return nil
	}

	return proto.Clone(n.number).(*phonenumbers.PhoneNumber)
}

// String writes n in E.164, or "" for the zero Number.
func (n Number) String() string {
	return n.E164()
}

// MarshalJSON writes n as a string in E.164, or null for the zero Number.
func (n Number) MarshalJSON() ([]byte, error) {
	if n.IsZero() {
		return []byte("null"), nil
	}

	return json.Marshal(n.E164())
}

// UnmarshalJSON reads a number in international format, or null or "" as
// the zero Number.
func (n *Number) UnmarshalJSON(data []byte) error {
	var text *string
	if err := json.Unmarshal(data, &text); err != nil {
		return fmt.Errorf("phone: a number in JSON must be a string: %w", err)
	}
	if text == nil {
		*n = Number{}
		return nil
	}

	return n.parseStored(*text)
}

// Value writes n to the database in E.164, or NULL for the zero Number.
func (n Number) Value() (driver.Value, error) {
	if n.IsZero() {
		return nil, nil
	}

	return n.E164(), nil
}

// Scan reads a number in international format from the database, such as
// one Value wrote. NULL and "" read as the zero Number.
func (n *Number) Scan(src any) error {
	switch src := src.(type) {
	case nil:
		*n = Number{}
		return nil
	case string:
		return n.parseStored(src)
	case []byte:
		return n.parseStored(string(src))
	}

	return fmt.Errorf("phone: can't scan a %T into a Number", src)
}

func (n *Number) parseStored(text string) error {
	if text == "" {
		*n = Number{}
		return nil
	}
	// Any number in international format reads back, even one with no
	// country, such as +1 555 555 5555, which ParseLenient accepts.
	parsed, err := Parse(text)
	if err != nil {
		return fmt.Errorf("%w: a stored number must be in international format", ErrUnparsable)
	}
	*n = parsed

	return nil
}
