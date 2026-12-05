package phone

import (
	"fmt"
	"strings"

	"github.com/nyaruka/phonenumbers/v2"
)

// Type is a kind of phone number, such as [Mobile] or [FixedLine]. The
// values are libphonenumber's, so the zero Type is [FixedLine], not
// [Unknown]: set a Type field explicitly.
type Type int

// The types of phone numbers that libphonenumber tells apart.
const (
	FixedLine         = Type(phonenumbers.FIXED_LINE)
	Mobile            = Type(phonenumbers.MOBILE)
	FixedLineOrMobile = Type(phonenumbers.FIXED_LINE_OR_MOBILE)
	TollFree          = Type(phonenumbers.TOLL_FREE)
	PremiumRate       = Type(phonenumbers.PREMIUM_RATE)
	SharedCost        = Type(phonenumbers.SHARED_COST)
	VoIP              = Type(phonenumbers.VOIP)
	PersonalNumber    = Type(phonenumbers.PERSONAL_NUMBER)
	Pager             = Type(phonenumbers.PAGER)
	UAN               = Type(phonenumbers.UAN)
	Voicemail         = Type(phonenumbers.VOICEMAIL)
	Unknown           = Type(phonenumbers.UNKNOWN)
)

var typeNames = map[Type]string{
	FixedLine:         "fixed_line",
	Mobile:            "mobile",
	FixedLineOrMobile: "fixed_line_or_mobile",
	TollFree:          "toll_free",
	PremiumRate:       "premium_rate",
	SharedCost:        "shared_cost",
	VoIP:              "voip",
	PersonalNumber:    "personal_number",
	Pager:             "pager",
	UAN:               "uan",
	Voicemail:         "voicemail",
	Unknown:           "unknown",
}

// String returns the type's name, such as "fixed_line".
func (t Type) String() string {
	if name, ok := typeNames[t]; ok {
		return name
	}

	return fmt.Sprintf("Type(%d)", int(t))
}

// ParseType returns the type with the name, in any case, such as "mobile" or
// "FIXED_LINE". For a name it doesn't know it returns [Unknown] and an
// error.
func ParseType(name string) (Type, error) {
	for t, typeName := range typeNames {
		if strings.EqualFold(typeName, name) {
			return t, nil
		}
	}

	return Unknown, fmt.Errorf("phone: %q isn't a type of phone number", name)
}

// Format is a way to write a phone number, such as [E164] or [National].
type Format int

// The formats of phone numbers.
const (
	// E164 writes +3212345678.
	E164 = Format(phonenumbers.E164)
	// International writes +32 12 34 56 78.
	International = Format(phonenumbers.INTERNATIONAL)
	// National writes 012 34 56 78.
	National = Format(phonenumbers.NATIONAL)
	// RFC3966 writes tel:+32-12-34-56-78.
	RFC3966 = Format(phonenumbers.RFC3966)
)

var formatNames = map[Format]string{
	E164:          "e164",
	International: "international",
	National:      "national",
	RFC3966:       "rfc3966",
}

// String returns the format's name, such as "national".
func (f Format) String() string {
	if name, ok := formatNames[f]; ok {
		return name
	}

	return fmt.Sprintf("Format(%d)", int(f))
}

// ParseFormat returns the format with the name, in any case, such as
// "national" or "E164". For a name it doesn't know it returns an error with
// [E164], the zero Format, so check the error.
func ParseFormat(name string) (Format, error) {
	for f, formatName := range formatNames {
		if strings.EqualFold(formatName, name) {
			return f, nil
		}
	}

	return 0, fmt.Errorf("phone: %q isn't a phone number format", name)
}
