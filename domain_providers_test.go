package faker_test

import (
	"net"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/martin3zra/faker"
)

func TestUUIDFormat(t *testing.T) {
	re := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	g := faker.New(faker.WithSeed(1))
	seen := map[string]bool{}
	for range 500 {
		u := g.UUID()
		if !re.MatchString(u) {
			t.Fatalf("invalid uuid v4: %q", u)
		}
		if seen[u] {
			t.Fatalf("duplicate uuid: %q", u)
		}
		seen[u] = true
	}
}

func TestCreditCardLuhnValid(t *testing.T) {
	g := faker.New(faker.WithSeed(2))
	for range 200 {
		cc := g.CreditCard()
		if len(cc) != 16 {
			t.Fatalf("credit card length %d: %q", len(cc), cc)
		}
		if !luhnValid(cc) {
			t.Fatalf("credit card not Luhn-valid: %q", cc)
		}
	}
}

func luhnValid(number string) bool {
	sum := 0
	double := false
	for i := len(number) - 1; i >= 0; i-- {
		d := int(number[i] - '0')
		if d < 0 || d > 9 {
			return false
		}
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return sum%10 == 0
}

func TestMACAndIPv6(t *testing.T) {
	g := faker.New(faker.WithSeed(3))
	for range 100 {
		if _, err := net.ParseMAC(g.MAC()); err != nil {
			t.Fatalf("invalid MAC: %v", err)
		}
		ip := g.IPv6()
		if net.ParseIP(ip) == nil || !strings.Contains(ip, ":") {
			t.Fatalf("invalid IPv6: %q", ip)
		}
	}
}

func TestHexColor(t *testing.T) {
	re := regexp.MustCompile(`^#[0-9A-F]{6}$`)
	g := faker.New(faker.WithSeed(4))
	for range 100 {
		if c := g.HexColor(); !re.MatchString(c) {
			t.Fatalf("invalid hex color: %q", c)
		}
	}
}

func TestPriceRange(t *testing.T) {
	g := faker.New(faker.WithSeed(5))
	for range 100 {
		p := g.Price()
		if p < 0 || p > 10000 {
			t.Fatalf("price out of range: %v", p)
		}
	}
}

func TestDateRecent(t *testing.T) {
	g := faker.New(faker.WithSeed(6))
	now := time.Now()
	tenYears := now.AddDate(-11, 0, 0)
	for range 100 {
		d := g.Date()
		if d.After(now) || d.Before(tenYears) {
			t.Fatalf("date out of expected window: %v", d)
		}
	}
}

func TestNewProviderAccessorsNonEmpty(t *testing.T) {
	g := faker.New(faker.WithSeed(7))
	cases := map[string]func() string{
		"Phone": g.Phone, "Password": g.Password, "UserAgent": g.UserAgent,
		"Currency": g.Currency, "IBAN": g.IBAN,
		"Product": g.Product, "Department": g.Department, "Barcode": g.Barcode,
		"Color": g.Color, "Company": g.Company, "JobTitle": g.JobTitle,
		"CatchPhrase": g.CatchPhrase, "Animal": g.Animal, "Food": g.Food,
		"Vehicle": g.Vehicle, "Sport": g.Sport, "Book": g.Book, "Movie": g.Movie,
	}
	for name, fn := range cases {
		if fn() == "" {
			t.Errorf("%s() returned empty", name)
		}
	}
}

func TestDomainProvidersViaTags(t *testing.T) {
	type Row struct {
		ID       string    `fake:"uuid"`
		Card     string    `fake:"credit_card"`
		Cur      string    `fake:"currency"`
		When     time.Time `fake:"datetime"`
		Category string    `fake:"department"`
	}
	g := faker.New(faker.WithSeed(8))
	r, err := faker.Struct[Row](g)
	if err != nil {
		t.Fatal(err)
	}
	if r.ID == "" || r.Card == "" || r.Cur == "" || r.Category == "" || r.When.IsZero() {
		t.Fatalf("tag-driven domain providers failed: %+v", r)
	}
}
