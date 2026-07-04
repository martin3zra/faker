// Package invoice_test demonstrates realistic invoice test-fixture scenarios
// built with faker + builder: single/multi line, taxes, discounts, currency,
// numbering, relations, and the validation-failure cases every invoicing
// system needs fixtures for.
package invoice_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/martin3zra/faker"
	"github.com/martin3zra/faker/builder"
)

// --- domain model ---

type InvoiceLine struct {
	ItemType  string  `fake:"oneof=inventory,service"`
	SKU       string  `fake:"-"`
	Serial    string  `fake:"-"`
	Lot       string  `fake:"-"`
	Desc      string  `fake:"sentence"`
	Qty       float64 `fake:"between=1,10"`
	UnitPrice float64 `fake:"price"`
	TaxRate   float64 `fake:"-"`
	Discount  float64 `fake:"-"`
}

type Invoice struct {
	ID             int           `fake:"between=1,999999,unique"`
	Number         string        `fake:"-"`
	CustomerID     int           `fake:"between=1,5000"`
	CustomerActive bool          `fake:"-"`
	Currency       string        `fake:"currency_code"`
	ExchangeRate   float64       `fake:"-"`
	IssueDate      time.Time     `fake:"date"`
	DueDate        time.Time     `fake:"-"`
	PaymentTerms   string        `fake:"oneof=net_15,net_30,net_60"`
	Notes          string        `fake:"paragraph,nullable=50"`
	Attachments    []string      `fake:"-"`
	GlobalDiscount float64       `fake:"-"`
	Shipping       float64       `fake:"-"`
	EstimateID     int           `fake:"-"`
	SalesOrderID   int           `fake:"-"`
	Lines          []InvoiceLine `fake:"-"`
}

// validateInvoice is a stand-in for the caller's real domain validator. The
// "(fail)" scenarios below build a deliberately invalid Invoice and assert
// this rejects it.
func validateInvoice(inv Invoice) error {
	if inv.CustomerID <= 0 {
		return errors.New("invoice: customer required")
	}
	if !inv.CustomerActive {
		return errors.New("invoice: customer is inactive")
	}
	if len(inv.Lines) == 0 {
		return errors.New("invoice: at least one line required")
	}
	for _, l := range inv.Lines {
		if l.Qty < 0 {
			return fmt.Errorf("invoice: negative quantity %v", l.Qty)
		}
	}
	return nil
}

// newInvoiceFactory returns a fresh factory per test case (Factory state
// accumulates via Set/With, so never share one across subtests). Defaults to
// an active customer so only the failure scenarios need to override it.
func newInvoiceFactory(g *faker.Generator) *builder.Factory[Invoice] {
	return builder.New[Invoice](g).Set(func(i *Invoice) { i.CustomerActive = true })
}

func newLineFactory(g *faker.Generator) *builder.Factory[InvoiceLine] {
	return builder.New[InvoiceLine](g)
}

// todaysRate stands in for a real FX lookup.
func todaysRate() float64 { return 1.0842 }

// --- line items ---

func TestInvoiceLineItems(t *testing.T) {
	g := faker.New(faker.WithSeed(1))

	t.Run("one line", func(t *testing.T) {
		inv := builder.Has(newInvoiceFactory(g), "Lines", newLineFactory(g), 1).Build()
		if len(inv.Lines) != 1 {
			t.Fatalf("want 1 line, got %d", len(inv.Lines))
		}
	})

	t.Run("multiple lines", func(t *testing.T) {
		inv := builder.Has(newInvoiceFactory(g), "Lines", newLineFactory(g), 5).Build()
		if len(inv.Lines) != 5 {
			t.Fatalf("want 5 lines, got %d", len(inv.Lines))
		}
	})

	t.Run("inventory items", func(t *testing.T) {
		line := newLineFactory(g).Set(func(l *InvoiceLine) {
			l.ItemType = "inventory"
			l.SKU = "SKU-" + g.UUID()[:8]
		})
		inv := builder.Has(newInvoiceFactory(g), "Lines", line, 3).Build()
		for _, l := range inv.Lines {
			if l.ItemType != "inventory" || l.SKU == "" {
				t.Fatalf("bad inventory line: %+v", l)
			}
		}
	})

	t.Run("service items", func(t *testing.T) {
		line := newLineFactory(g).Set(func(l *InvoiceLine) { l.ItemType = "service" })
		inv := builder.Has(newInvoiceFactory(g), "Lines", line, 3).Build()
		for _, l := range inv.Lines {
			if l.ItemType != "service" {
				t.Fatalf("bad service line: %+v", l)
			}
		}
	})

	t.Run("mixed items", func(t *testing.T) {
		inv := newInvoiceFactory(g).Build()

		goods, err := newLineFactory(g).Set(func(l *InvoiceLine) { l.ItemType = "inventory" }).Count(2).Many()
		if err != nil {
			t.Fatal(err)
		}
		services, err := newLineFactory(g).Set(func(l *InvoiceLine) { l.ItemType = "service" }).Count(2).Many()
		if err != nil {
			t.Fatal(err)
		}
		inv.Lines = append(goods, services...)

		if len(inv.Lines) != 4 {
			t.Fatalf("want 4 lines, got %d", len(inv.Lines))
		}
	})

	t.Run("decimal quantities", func(t *testing.T) {
		line := newLineFactory(g).Set(func(l *InvoiceLine) { l.Qty = 2.5 })
		inv := builder.Has(newInvoiceFactory(g), "Lines", line, 1).Build()
		if inv.Lines[0].Qty != 2.5 {
			t.Fatalf("want qty 2.5, got %v", inv.Lines[0].Qty)
		}
	})

	t.Run("decimal prices", func(t *testing.T) {
		// price provider already returns 2-decimal floats; no override needed.
		inv := builder.Has(newInvoiceFactory(g), "Lines", newLineFactory(g), 1).Build()
		if inv.Lines[0].UnitPrice < 0 {
			t.Fatalf("bad price: %v", inv.Lines[0].UnitPrice)
		}
	})

	t.Run("serial numbers", func(t *testing.T) {
		line := newLineFactory(g).Set(func(l *InvoiceLine) { l.Serial = g.UUID() })
		inv := builder.Has(newInvoiceFactory(g), "Lines", line, 1).Build()
		if inv.Lines[0].Serial == "" {
			t.Fatal("want serial set")
		}
	})

	t.Run("lot numbers", func(t *testing.T) {
		line := newLineFactory(g).Set(func(l *InvoiceLine) {
			l.Lot = fmt.Sprintf("LOT-%d", g.IntRange(1000, 9999))
		})
		inv := builder.Has(newInvoiceFactory(g), "Lines", line, 1).Build()
		if inv.Lines[0].Lot == "" {
			t.Fatal("want lot set")
		}
	})

	t.Run("duplicated items", func(t *testing.T) {
		const sku = "SKU-DUPLICATE"
		l1, err := newLineFactory(g).Set(func(l *InvoiceLine) { l.SKU = sku }).One()
		if err != nil {
			t.Fatal(err)
		}
		l2, err := newLineFactory(g).Set(func(l *InvoiceLine) { l.SKU = sku }).One()
		if err != nil {
			t.Fatal(err)
		}
		inv := newInvoiceFactory(g).Build()
		inv.Lines = []InvoiceLine{l1, l2}

		if inv.Lines[0].SKU != inv.Lines[1].SKU {
			t.Fatal("want duplicated SKU across lines")
		}
	})

	t.Run("maximum items", func(t *testing.T) {
		const maxAllowed = 500
		inv := builder.Has(newInvoiceFactory(g), "Lines", newLineFactory(g), maxAllowed).Build()
		if len(inv.Lines) != maxAllowed {
			t.Fatalf("want %d lines, got %d", maxAllowed, len(inv.Lines))
		}
	})

	t.Run("10,000 lines", func(t *testing.T) {
		if testing.Short() {
			t.Skip("skipping large-fixture test in -short mode")
		}
		inv := builder.Has(newInvoiceFactory(g), "Lines", newLineFactory(g), 10_000).Build()
		if len(inv.Lines) != 10_000 {
			t.Fatalf("want 10000 lines, got %d", len(inv.Lines))
		}
	})

	t.Run("negative quantity (fail)", func(t *testing.T) {
		line := newLineFactory(g).Set(func(l *InvoiceLine) { l.Qty = -5 })
		inv := builder.Has(newInvoiceFactory(g), "Lines", line, 1).Build()
		if err := validateInvoice(inv); err == nil {
			t.Fatal("want validation error for negative quantity")
		}
	})

	t.Run("zero quantity", func(t *testing.T) {
		line := newLineFactory(g).Set(func(l *InvoiceLine) { l.Qty = 0 })
		inv := builder.Has(newInvoiceFactory(g), "Lines", line, 1).Build()
		if inv.Lines[0].Qty != 0 {
			t.Fatalf("want qty 0, got %v", inv.Lines[0].Qty)
		}
	})

	t.Run("zero price", func(t *testing.T) {
		line := newLineFactory(g).Set(func(l *InvoiceLine) { l.UnitPrice = 0 })
		inv := builder.Has(newInvoiceFactory(g), "Lines", line, 1).Build()
		if inv.Lines[0].UnitPrice != 0 {
			t.Fatalf("want price 0, got %v", inv.Lines[0].UnitPrice)
		}
	})
}

// --- amounts: taxes, discounts, shipping ---

func TestInvoiceAmounts(t *testing.T) {
	g := faker.New(faker.WithSeed(2))

	t.Run("without taxes", func(t *testing.T) {
		line := newLineFactory(g).Set(func(l *InvoiceLine) { l.TaxRate = 0 })
		inv := builder.Has(newInvoiceFactory(g), "Lines", line, 2).Build()
		for _, l := range inv.Lines {
			if l.TaxRate != 0 {
				t.Fatalf("want no tax, got %v", l.TaxRate)
			}
		}
	})

	t.Run("with taxes", func(t *testing.T) {
		line := newLineFactory(g).Set(func(l *InvoiceLine) { l.TaxRate = 15 })
		inv := builder.Has(newInvoiceFactory(g), "Lines", line, 2).Build()
		for _, l := range inv.Lines {
			if l.TaxRate != 15 {
				t.Fatalf("want 15%% tax, got %v", l.TaxRate)
			}
		}
	})

	t.Run("with discounts", func(t *testing.T) {
		line := newLineFactory(g).Set(func(l *InvoiceLine) { l.Discount = 10 })
		inv := builder.Has(newInvoiceFactory(g), "Lines", line, 2).Build()
		for _, l := range inv.Lines {
			if l.Discount != 10 {
				t.Fatalf("want line discount, got %v", l.Discount)
			}
		}
	})

	t.Run("with global discount", func(t *testing.T) {
		inv := newInvoiceFactory(g).Set(func(i *Invoice) { i.GlobalDiscount = 50 }).Build()
		if inv.GlobalDiscount != 50 {
			t.Fatalf("want global discount 50, got %v", inv.GlobalDiscount)
		}
	})

	t.Run("with shipping", func(t *testing.T) {
		inv := newInvoiceFactory(g).Set(func(i *Invoice) { i.Shipping = 12.50 }).Build()
		if inv.Shipping != 12.50 {
			t.Fatalf("want shipping 12.50, got %v", inv.Shipping)
		}
	})
}

// --- metadata: notes, attachments, dates, payment terms ---

func TestInvoiceMetadata(t *testing.T) {
	g := faker.New(faker.WithSeed(3))

	t.Run("with notes", func(t *testing.T) {
		inv := newInvoiceFactory(g).Set(func(i *Invoice) { i.Notes = g.Paragraph() }).Build()
		if inv.Notes == "" {
			t.Fatal("want notes present")
		}
	})

	t.Run("with attachments", func(t *testing.T) {
		inv := newInvoiceFactory(g).Set(func(i *Invoice) {
			i.Attachments = []string{"invoice.pdf", "receipt.png"}
		}).Build()
		if len(inv.Attachments) != 2 {
			t.Fatalf("want 2 attachments, got %d", len(inv.Attachments))
		}
	})

	t.Run("with due date", func(t *testing.T) {
		inv := newInvoiceFactory(g).Set(func(i *Invoice) {
			i.DueDate = i.IssueDate.AddDate(0, 0, 30)
		}).Build()
		if !inv.DueDate.After(inv.IssueDate) {
			t.Fatal("want due date after issue date")
		}
	})

	t.Run("with payment terms", func(t *testing.T) {
		inv := newInvoiceFactory(g).Build()
		switch inv.PaymentTerms {
		case "net_15", "net_30", "net_60":
		default:
			t.Fatalf("unexpected payment terms %q", inv.PaymentTerms)
		}
	})

	t.Run("future date", func(t *testing.T) {
		inv := newInvoiceFactory(g).Set(func(i *Invoice) {
			i.IssueDate = time.Now().AddDate(0, 0, 30)
		}).Build()
		if !inv.IssueDate.After(time.Now()) {
			t.Fatal("want issue date in the future")
		}
	})

	t.Run("previous period", func(t *testing.T) {
		inv := newInvoiceFactory(g).Set(func(i *Invoice) {
			i.IssueDate = time.Now().AddDate(0, -1, 0)
		}).Build()
		if !inv.IssueDate.Before(time.Now()) {
			t.Fatal("want issue date in the past")
		}
	})
}

// --- numbering ---

func TestInvoiceNumbering(t *testing.T) {
	g := faker.New(faker.WithSeed(4))

	t.Run("auto numbering", func(t *testing.T) {
		invoices, err := newInvoiceFactory(g).Count(200).Many()
		if err != nil {
			t.Fatal(err)
		}
		seen := map[int]bool{}
		for _, inv := range invoices {
			if seen[inv.ID] {
				t.Fatalf("duplicate auto ID %d", inv.ID)
			}
			seen[inv.ID] = true
		}
	})

	t.Run("manual numbering", func(t *testing.T) {
		inv := newInvoiceFactory(g).Set(func(i *Invoice) { i.Number = "INV-000123" }).Build()
		if inv.Number != "INV-000123" {
			t.Fatalf("want manual number, got %q", inv.Number)
		}
	})

	t.Run("custom numbering", func(t *testing.T) {
		inv := newInvoiceFactory(g).Set(func(i *Invoice) {
			i.Number = fmt.Sprintf("CUST-%05d", i.ID)
		}).Build()
		want := fmt.Sprintf("CUST-%05d", inv.ID)
		if inv.Number != want {
			t.Fatalf("want %q, got %q", want, inv.Number)
		}
	})
}

// --- currency ---

func TestInvoiceCurrency(t *testing.T) {
	g := faker.New(faker.WithSeed(5))

	t.Run("foreign currency", func(t *testing.T) {
		inv := newInvoiceFactory(g).Set(func(i *Invoice) { i.Currency = "EUR" }).Build()
		if inv.Currency != "EUR" {
			t.Fatalf("want EUR, got %q", inv.Currency)
		}
	})

	t.Run("using exchange rate", func(t *testing.T) {
		inv := newInvoiceFactory(g).Set(func(i *Invoice) { i.ExchangeRate = 1.08 }).Build()
		if inv.ExchangeRate != 1.08 {
			t.Fatalf("want rate 1.08, got %v", inv.ExchangeRate)
		}
	})

	t.Run("using today's rate", func(t *testing.T) {
		inv := newInvoiceFactory(g).Set(func(i *Invoice) { i.ExchangeRate = todaysRate() }).Build()
		if inv.ExchangeRate != todaysRate() {
			t.Fatalf("want today's rate, got %v", inv.ExchangeRate)
		}
	})
}

// --- relations: derived from another document ---

func TestInvoiceRelations(t *testing.T) {
	g := faker.New(faker.WithSeed(6))

	t.Run("from estimate", func(t *testing.T) {
		const estimateID = 4242
		inv := builder.For(newInvoiceFactory(g), "EstimateID", estimateID).Build()
		if inv.EstimateID != estimateID {
			t.Fatalf("want estimate ID %d, got %d", estimateID, inv.EstimateID)
		}
	})

	t.Run("from sales order", func(t *testing.T) {
		const salesOrderID = 777
		inv := builder.For(newInvoiceFactory(g), "SalesOrderID", salesOrderID).Build()
		if inv.SalesOrderID != salesOrderID {
			t.Fatalf("want sales order ID %d, got %d", salesOrderID, inv.SalesOrderID)
		}
	})
}

// --- validation failures ---
// faker only shapes the fixture; the domain validator decides pass/fail.

func TestInvoiceValidationFailures(t *testing.T) {
	g := faker.New(faker.WithSeed(7))

	t.Run("inactive customer", func(t *testing.T) {
		line := newLineFactory(g)
		inv := builder.Has(newInvoiceFactory(g).Set(func(i *Invoice) { i.CustomerActive = false }), "Lines", line, 1).Build()
		if err := validateInvoice(inv); err == nil {
			t.Fatal("want validation error for inactive customer")
		}
	})

	t.Run("without customer", func(t *testing.T) {
		line := newLineFactory(g)
		inv := builder.Has(newInvoiceFactory(g).Set(func(i *Invoice) { i.CustomerID = 0 }), "Lines", line, 1).Build()
		if err := validateInvoice(inv); err == nil {
			t.Fatal("want validation error for missing customer")
		}
	})

	t.Run("without items", func(t *testing.T) {
		inv := newInvoiceFactory(g).Build() // no Has: Lines stays nil
		if err := validateInvoice(inv); err == nil {
			t.Fatal("want validation error for no items")
		}
	})
}
