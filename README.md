# Phone numbers for Laravel Go

A port of [propaganistas/laravel-phone](https://github.com/Propaganistas/Laravel-Phone) to [Laravel Go](https://laravel.com/go): phone number validation, formatting and storage, built on [nyaruka/phonenumbers](https://github.com/nyaruka/phonenumbers), the Go port of Google's libphonenumber.

- A validation rule for numbers of given countries, or of the country in another field, with allowed or blocked types such as mobile, a lenient mode, and an international mode
- `phone.Number`, which formats numbers in E.164, international, national and RFC 3966 formats, or for dialing from a country, and tells their country and type
- Equality checks between numbers written in different ways
- A model column type that stores numbers in E.164 and reads them back, and `phone.RawNumber` for keeping a number as the user typed it
- JSON in E.164, and a `phone` function for views

> **Status:** early release (`v0.x`). The API may change before `v1.0.0`; breaking changes will be listed in the release notes.

## Installation

```shell
go get github.com/orhan17/laravel-phone-go
```

List the package in `bootstrap/app.go`:

```go
import phone "github.com/orhan17/laravel-phone-go"

Packages: []laravel.Package{phone.New()},
```

The package gives the rule its [default countries and message](#configuration) and adds the `phone` view function. The rule and `phone.Number` also work without it.

## Usage

### Validation

Add `phone.Rule` to a field's rules. Each method returns a changed copy, so a rule may be kept in a variable and shared:

```go
var phoneRule = phone.Rule{}.Mobile()

type UpdateProfile struct {
	Phone        string `json:"phone"`
	PhoneCountry string `json:"phone_country"`
}

func (f *UpdateProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PhoneCountry, rule.Size(2)),
		rule.Field(&f.Phone, rule.Required, phoneRule),
	)
}
```

`phone.Rule{}` passes a valid number in international format, such as `+32 12 34 56 78`. A number in national format, such as `012 34 56 78`, needs a country:

- The field named like the phone field with `_country` appended, such as `phone_country` above, is the user's country.
- `CountryField` names another field: a pointer such as `&f.Country`, or its name such as `"address.country"`. Names are relative to the struct whose `Rules` method holds the rule.
- `Country("BE", "NL")` lists the countries the number must belong to. The country field then only chooses among them: a request that sends `phone_country=US` can't add the United States. Without `Country`, the rule uses the [default countries](#configuration), and the country field adds the user's country to them, as in Laravel.

Countries are ISO 3166-1 alpha-2 codes in any case. Once a rule has countries, a number in international format must belong to one of them too. To also accept any valid international number, add `International()`:

```go
phone.Rule{}.Country("BE").International()
```

Allow or block types with `Type` and `NotType`, or the `Mobile` and `FixedLine` shortcuts. A rule can't do both, and returns `phone.ErrTypeAndNotType` if it does:

```go
phone.Rule{}.Type(phone.Mobile, phone.VoIP)
phone.Rule{}.NotType(phone.PremiumRate)
```

In countries where mobile and fixed line numbers look the same, such as the United States, a number is of type `phone.FixedLineOrMobile`, which passes `Mobile` and `FixedLine` too.

`Lenient()` checks only the length of numbers, not the patterns of each country's numbers. With several countries, a lenient number takes the first country it is valid in, and only then the first whose length fits.

The error reads "The phone field must be a valid number." Replace it for one rule with `Message`, which may use `:attribute`:

```go
phone.Rule{}.Message("Please enter a valid :attribute.")
```

Like the built-in rules, the rule skips a missing or empty field, so add `rule.Required` when the number must be there.

Keep the form's field a `string`, and parse it in your handler with the rule's `Parse`, which uses the rule's countries, the default countries and its leniency, as validation did:

```go
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}
	number, err := phoneRule.Parse(r, form.Phone, form.PhoneCountry)
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if err := model.Update(r, user, db.Values{"phone": number}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

### Numbers

`phone.Parse` reads a number in international format, or in the national format of one of the countries you give it. An international number keeps its own country:

```go
number, err := phone.Parse("012/34.56.78", "BE")

number.E164()          // +3212345678
number.International() // +32 12 34 56 78
number.National()      // 012 34 56 78
number.RFC3966()       // tel:+32-12-34-56-78
number.Format(phone.National)
number.String()        // +3212345678
number.Raw()           // 012/34.56.78
```

`Parse` returns an error wrapping `phone.ErrUnparsable` when it can't read the number, such as a national number that isn't valid in any of the countries. A number in international format comes back even when it doesn't exist, such as one that is too short, so check those with `IsValid`. An extension such as `ext. 123` shows in `International` and `National`, but E.164, and so the database, JSON and `Equals`, leave it out. `phone.ParseLenient` finds the country by the number's length alone, and its numbers' `IsValid` checks only the length.

Format a number the way it is dialed from a country, or from a mobile phone in a country:

```go
fromBelgium, err := number.FormatForCountry("BE") // 012 34 56 78
fromHolland, err := number.FormatForCountry("NL") // 00 32 12 34 56 78
fromAmerica, err := number.FormatForCountry("US") // 011 32 12 34 56 78

onMobileInBelgium, err := number.FormatForMobileDialingInCountry("BE", false) // 012345678
onMobileElsewhere, err := number.FormatForMobileDialingInCountry("US", false) // +3212345678
```

Both return `phone.ErrInvalidCountry` for a country libphonenumber doesn't know.

Ask about a number:

```go
number.IsValid()                 // true
number.Country()                 // BE
number.IsOfCountry("BE", "NL")   // true
number.Type()                    // phone.FixedLine
number.IsOfType(phone.FixedLine) // true

phone.ValidCountry("be")         // true

typ, err := phone.ParseType("fixed_line")  // phone.FixedLine
format, err := phone.ParseFormat("national") // phone.National
```

Compare numbers with `Equals`, not `==`:

```go
number.Equals(other)                     // true when both are the same number
number.EqualsString("+32 12 34 56 78")   // true
number.EqualsString("012 34 56 78", "BE") // true
```

`number.PhoneNumber()` returns a copy as libphonenumber's type, for the functions of `github.com/nyaruka/phonenumbers/v2` that this package doesn't wrap, such as its geocoding and carrier lookups.

### Models

A `phone.Number` field stores the number in E.164 in a text column, and reads back any number in international format, even one with no country, such as `+1 555 555 5555`, which `Lenient` passes. The zero `Number` writes `NULL`, and a pointer field reads `NULL` as `nil`:

```go
type User struct {
	ID    int64         `json:"id"`
	Phone phone.Number  `json:"phone"`
	Fax   *phone.Number `json:"fax"`
}
```

```go
table.String("phone").Nullable()
table.String("fax").Nullable()
```

Numbers work in queries too, such as `model.Query[models.User]().WhereEq("phone", number)`. Reading a stored number that isn't in international format fails with `phone.ErrUnparsable`, so validate numbers before you save them.

To show users their number the way they typed it, store a `phone.RawNumber` over two columns with `db:",embed"`. A field named `Home` maps to `home_number` and `home_country`:

```go
type User struct {
	ID   int64           `json:"id"`
	Home phone.RawNumber `json:"home" db:",embed"`
}

user.Home = phone.RawNumber{Number: form.Phone, Country: form.PhoneCountry}

number, err := user.Home.Parse() // tries Home.Country, then any countries you pass
```

### JSON

A `phone.Number` encodes as a string in E.164, and the zero `Number` as `null`. Decoding reads a number in international format, and `null` or `""` as the zero `Number`.

### Views

The package adds a `phone` function to every view. It writes a `Number` in E.164, or in the format you name. A number given as text takes its countries after it, and shows as it is when it doesn't parse:

```html
<p>{{phone .User.Phone}}</p>
<p>{{phone .User.Phone "national"}}</p>
<p>{{phone .Form.Phone "BE" "international"}}</p>
```

## Testing

Check the rule's errors with the test client's validation assertions:

```go
client.PostJSON("/api/profile", map[string]any{"phone": "012 34 56 78", "phone_country": "NL"}).
	AssertUnprocessable().
	AssertInvalidMessage("phone", "must be a valid number")
```

The package's own tests run with `go test -race ./...`.

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `PHONE_DEFAULT_COUNTRIES` | none | Countries, separated by commas, that rules without `Country` check numbers against, such as `BE,US` |

`phone.New` takes functions that change the `phone.Config` read from the environment:

```go
phone.New(func(cfg *phone.Config) {
	cfg.DefaultCountries = []string{"BE", "US"}
	cfg.Message = "Please enter a valid :attribute."
})
```

An unknown default country stops the application from starting.

## Differences from the Laravel package

- **Typed rules:** Laravel Go rules are values, not strings, so there is no `phone:BE,mobile` syntax and no `Rule::phone()` macro. Write `phone.Rule{}.Country("BE").Mobile()`. `CountryField` also takes a pointer to the field.
- **The country field:** with `Country(...)`, the field's country must be one of the rule's countries, where Laravel adds it to them, so a request can't widen the list.
- **Default countries:** `Phone::setDefaultCountry` sets a global. Here they are per application, from `PHONE_DEFAULT_COUNTRIES` or `Config.DefaultCountries`.
- **Messages:** Laravel Go has no translation files, so there is no `validation.phone` key. Set `Config.Message` for every rule, or `Rule.Message` for one.
- **Parsing up front:** the PHP `PhoneNumber` takes any text and throws when you format it. `phone.Parse` returns the error instead, so formatting never fails and `String` has no fallback to the raw text. Lenient mode is chosen with `phone.ParseLenient` rather than `->lenient()`.
- **Types and formats:** they are typed constants, such as `phone.Mobile`, with `ParseType` and `ParseFormat` for names. The short number types of the PHP enum (`EMERGENCY`, `SHORT_CODE`, `STANDARD_RATE`) are left out, because libphonenumber never gives a full number those types.
- **Casts:** Go has no attribute casts. `phone.Number` is the `E164PhoneNumberCast`: build the number with its country before you assign it, so the PHP package's warning about setting `phone_country` first doesn't apply. A column type can't read other columns, so a stored number must be in international format, as `E164PhoneNumberCast` already expects.
- **Raw numbers:** `RawPhoneNumberCast` keeps the number in `phone` and its country in `phone_country`. `phone.RawNumber` uses two columns named after the field, `<field>_number` and `<field>_country`, encodes to JSON as an object, and tries its own country before the ones you pass to `Parse`.
- **Helpers:** the `phone()` helper is `phone.Parse` with the format methods, plus the `phone` view function. `notEquals` is `!number.Equals(other)`, and `equals` with text is `EqualsString`.
- **Not ported:** `Macroable` (Go has no macros) and PHP serialization (numbers travel as JSON in E.164).

## Contributing

Contributions are welcome, from bug reports to the features of the Laravel package that aren't ported yet. If you use the package and miss something, open an issue or send a pull request. [CONTRIBUTING.md](CONTRIBUTING.md) explains how to run the checks.

## License

MIT. See [LICENSE.md](LICENSE.md).
