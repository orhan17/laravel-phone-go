package phone_test

import (
	"slices"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	phone "github.com/orhan17/laravel-phone-go"
)

func TestRegisterReadsTheEnvironment(t *testing.T) {
	pkg := phone.New()
	newApp(t, pkg, laraveltestEnv("PHONE_DEFAULT_COUNTRIES", "be, us"))

	cfg := pkg.Config()
	if !slices.Equal(cfg.DefaultCountries, []string{"BE", "US"}) || cfg.Message != phone.DefaultMessage {
		t.Errorf("Config() = %+v", cfg)
	}
}

func TestRegisterAppliesTheConfigureFunctions(t *testing.T) {
	countries := []string{"nl"}
	pkg := phone.New(
		func(cfg *phone.Config) { cfg.DefaultCountries = append(cfg.DefaultCountries, countries...) },
		func(cfg *phone.Config) { cfg.Message = "Not a phone." },
	)
	newApp(t, pkg, laraveltestEnv("PHONE_DEFAULT_COUNTRIES", "BE"))

	cfg := pkg.Config()
	if !slices.Equal(cfg.DefaultCountries, []string{"BE", "NL"}) || cfg.Message != "Not a phone." {
		t.Errorf("Config() = %+v", cfg)
	}
	if countries[0] != "nl" {
		t.Error("Register changed the application's slice")
	}
}

func TestRegisterRefusesAnUnknownCountry(t *testing.T) {
	for _, pkg := range []*phone.Phone{
		phone.New(func(cfg *phone.Config) { cfg.DefaultCountries = []string{"BE", "XX"} }),
		phone.New(func(cfg *phone.Config) { cfg.DefaultCountries = []string{""} }),
	} {
		_, err := laravel.New(laravel.Options{
			Config:   laraveltest.Config(),
			Env:      config.NewEnv(nil),
			Packages: []laravel.Package{pkg},
		})
		if err == nil || !strings.Contains(err.Error(), "PHONE_DEFAULT_COUNTRIES") {
			t.Errorf("New = %v, want an error about PHONE_DEFAULT_COUNTRIES", err)
		}
	}
}

func TestViewFunction(t *testing.T) {
	app := newApp(t, phone.New())

	app.Get("/show").AssertOK().AssertSee("+3212345678|012 34 56 78|+32 12 34 56 79|tel:+32-12-34-56-78|012 34|+32470123456|012 34 56 78||")
	app.Get("/bad").AssertInternalServerError().AssertSee("neither a format nor a country")
	app.Get("/odd").AssertInternalServerError().AssertSee("can&#39;t format a int")
}
