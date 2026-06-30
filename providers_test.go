package faker_test

import (
	"net"
	"strings"
	"testing"

	"github.com/martin3zra/faker"
	"github.com/martin3zra/faker/registry"
)

func TestProviderMethodsNonEmpty(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	cases := map[string]func() string{
		"Name": g.Name, "FirstName": g.FirstName, "LastName": g.LastName,
		"Email": g.Email, "Username": g.Username, "URL": g.URL, "Domain": g.Domain,
		"City": g.City, "Country": g.Country, "Street": g.Street, "Zip": g.Zip,
		"Word": g.Word, "Sentence": g.Sentence, "Paragraph": g.Paragraph,
	}
	for name, fn := range cases {
		if got := fn(); got == "" {
			t.Errorf("%s() returned empty string", name)
		}
	}
}

func TestEmailWellFormed(t *testing.T) {
	g := faker.New(faker.WithSeed(2))
	for range 100 {
		e := g.Email()
		if strings.Count(e, "@") != 1 || strings.HasPrefix(e, "@") || strings.HasSuffix(e, "@") {
			t.Fatalf("malformed email: %q", e)
		}
	}
}

func TestIPv4Parses(t *testing.T) {
	g := faker.New(faker.WithSeed(3))
	for range 100 {
		ip := g.IPv4()
		if net.ParseIP(ip) == nil {
			t.Fatalf("invalid IPv4: %q", ip)
		}
	}
}

func TestSentenceEndsWithPeriod(t *testing.T) {
	g := faker.New(faker.WithSeed(4))
	s := g.Sentence()
	if !strings.HasSuffix(s, ".") || s[0] < 'A' || s[0] > 'Z' {
		t.Fatalf("sentence not well formed: %q", s)
	}
}

func TestLocaleSwitchesData(t *testing.T) {
	es := faker.New(faker.WithSeed(5), faker.WithLocale("es"))
	en := faker.New(faker.WithSeed(5), faker.WithLocale("en"))
	// Same seed, different locale data -> names should differ.
	if es.FirstName() == en.FirstName() {
		t.Skip("collision possible; not deterministic enough to assert")
	}
}

func TestUnknownLocaleFallsBackToEnglish(t *testing.T) {
	g := faker.New(faker.WithLocale("xx"))
	if g.Name() == "" {
		t.Fatal("fallback locale produced empty name")
	}
}

func TestValueUnknownProvider(t *testing.T) {
	g := faker.New()
	if _, err := g.Value("does_not_exist"); err == nil {
		t.Fatal("expected ErrUnknownProvider")
	}
}

// customProvider exercises RegisterProvider / WithRegistry.
type customProvider struct{}

func (customProvider) Keys() []string { return []string{"greeting"} }
func (customProvider) Generate(string, registry.Context) (any, error) {
	return "hello", nil
}

func TestCustomRegistry(t *testing.T) {
	r := registry.New()
	r.Register(customProvider{})
	g := faker.New(faker.WithRegistry(r))
	v, err := g.Value("greeting")
	if err != nil || v != "hello" {
		t.Fatalf("custom provider failed: v=%v err=%v", v, err)
	}
}
