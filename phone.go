// Package phone adds phone numbers to Laravel Go applications. It is a port
// of propaganistas/laravel-phone, built on github.com/nyaruka/phonenumbers,
// the Go port of Google's libphonenumber: a validation rule for countries and
// types of numbers, a [Number] type that formats and compares numbers and
// stores them in a model column in E.164, and a phone function for views.
package phone

import (
	"context"
	"fmt"
	"html/template"
	"strings"

	laravel "go.laravel.com"
)

// Config is the package's settings.
type Config struct {
	// DefaultCountries are the countries a [Rule] checks numbers against
	// when it names none. PHONE_DEFAULT_COUNTRIES sets them, separated by
	// commas, such as "BE,US".
	DefaultCountries []string
	// Message is the rule's error message. It is [DefaultMessage] unless
	// set.
	Message string
}

// Phone is the package. Install it with laravel.Options.Packages.
type Phone struct {
	configure []func(cfg *Config)
	cfg       Config
}

// New returns the package. Each configure function changes the settings
// that the package read from the environment.
func New(configure ...func(cfg *Config)) *Phone {
	return &Phone{configure: configure}
}

// Register installs the package in an application.
func (p *Phone) Register(app *laravel.Registrar) error {
	cfg := Config{
		DefaultCountries: app.Env().List("PHONE_DEFAULT_COUNTRIES"),
		Message:          DefaultMessage,
	}
	for _, change := range p.configure {
		change(&cfg)
	}

	countries := make([]string, 0, len(cfg.DefaultCountries))
	for _, country := range cfg.DefaultCountries {
		if !ValidCountry(country) {
			return fmt.Errorf("phone: the default country %q is unknown: set PHONE_DEFAULT_COUNTRIES to ISO 3166-1 alpha-2 codes, such as BE,US", country)
		}
		countries = append(countries, strings.ToUpper(country))
	}
	cfg.DefaultCountries = countries
	p.cfg = cfg

	app.Services(p)
	app.ViewFuncs(func(context.Context) template.FuncMap {
		return template.FuncMap{"phone": formatForView}
	})

	return nil
}

// Config returns the settings the package started with.
func (p *Phone) Config() Config {
	return p.cfg
}

// settings returns the installed package's settings, or the defaults when
// ctx has no application or the application didn't install the package, so
// the rule also works without it.
func settings(ctx context.Context) (cfg Config) {
	defer func() {
		if recover() != nil {
			cfg = Config{}
		}
	}()

	return laravel.ServicesOf[*Phone](ctx).cfg
}

// formatForView is the views' phone function: {{phone .User.Phone}} writes
// a Number in E.164, and the arguments after the number are format names,
// such as "national", and countries for a number given as text, as in
// {{phone .Form.Phone "BE" "international"}}. Text that isn't a number shows
// as it is.
func formatForView(number any, args ...string) (string, error) {
	format := E164
	var countries []string
	for _, arg := range args {
		if f, err := ParseFormat(arg); err == nil {
			format = f
			continue
		}
		if !ValidCountry(arg) {
			return "", fmt.Errorf("phone: %q is neither a format nor a country", arg)
		}
		countries = append(countries, arg)
	}

	var parsed Number
	switch value := number.(type) {
	case Number:
		parsed = value
	case *Number:
		if value != nil {
			parsed = *value
		}
	case *RawNumber:
		if value == nil {
			return "", nil
		}

		return formatForView(*value, args...)
	case RawNumber:
		var err error
		if parsed, err = value.Parse(countries...); err != nil {
			return value.Number, nil
		}
	case string:
		var err error
		if parsed, err = Parse(value, countries...); err != nil {
			return value, nil
		}
	default:
		return "", fmt.Errorf("phone: the phone function can't format a %T", number)
	}

	return parsed.Format(format), nil
}

var _ laravel.Package = (*Phone)(nil)
