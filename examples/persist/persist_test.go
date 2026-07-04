// Package persist_test demonstrates faker's current database story end to
// end: struct -> Row via ToRow, Factory -> Sink via builder.Emit, a real
// SQLite database via SQLSink, and atomic multi-table seeding via WithTx +
// Attach. It lives in its own module (see go.mod) so the sqlite driver never
// bleeds into the core faker module's dependency graph.
package persist_test

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/martin3zra/faker"
	"github.com/martin3zra/faker/builder"
)

type Invoice struct {
	ID         int     `fake:"between=1,999999,unique" db:"id"`
	CustomerID int     `fake:"between=1,5000"          db:"customer_id"`
	Total      float64 `fake:"price"                   db:"total"`
}

type InvoiceLine struct {
	InvoiceID int     `fake:"-"                db:"invoice_id"`
	SKU       string  `fake:"-"                db:"sku"`
	Qty       float64 `fake:"between=1,10"     db:"qty"`
	UnitPrice float64 `fake:"price"            db:"unit_price"`
}

// LineItem's ID is genuinely autoincrement: `db:"-"` keeps it out of the
// INSERT entirely, so SQLite assigns it. There's no way to know that value
// until after the row is persisted.
type LineItem struct {
	ID        int     `fake:"-"            db:"-"`
	InvoiceID int     `fake:"-"            db:"invoice_id"`
	SKU       string  `fake:"-"            db:"sku"`
	Qty       float64 `fake:"between=1,10" db:"qty"`
}

func openDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	schema := `
		CREATE TABLE invoices (
			id INTEGER PRIMARY KEY,
			customer_id INTEGER,
			total REAL
		);
		CREATE TABLE invoice_lines (
			invoice_id INTEGER,
			sku TEXT,
			qty REAL,
			unit_price REAL
		);
		CREATE TABLE invoice_tags (
			invoice_id INTEGER,
			tag_id INTEGER,
			added_by TEXT
		);
		CREATE TABLE line_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			invoice_id INTEGER,
			sku TEXT,
			qty REAL
		);`
	if _, err := db.Exec(schema); err != nil {
		t.Fatal(err)
	}
	return db
}

// --- 1. struct -> map, no DB involved ---

func TestToRow(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	inv := builder.New[Invoice](g).Build()

	row, err := faker.ToRow(inv)
	if err != nil {
		t.Fatal(err)
	}
	if row["id"] != inv.ID || row["customer_id"] != inv.CustomerID || row["total"] != inv.Total {
		t.Fatalf("row mismatch: %+v vs %+v", row, inv)
	}
}

// --- 2. Factory -> Sink, no DB: collect built rows in memory ---

func TestEmitToMemorySink(t *testing.T) {
	g := faker.New(faker.WithSeed(2))

	var rows faker.Rows
	invoices, err := builder.Emit(builder.New[Invoice](g).Count(5), faker.MemorySink(&rows))
	if err != nil {
		t.Fatal(err)
	}
	if len(invoices) != 5 || len(rows) != 5 {
		t.Fatalf("want 5/5, got %d/%d", len(invoices), len(rows))
	}
	if rows[0]["id"] != invoices[0].ID {
		t.Fatalf("row/struct id mismatch: %v vs %v", rows[0]["id"], invoices[0].ID)
	}
}

// --- 3. Factory -> real SQLite table, then a related child table ---

func TestEmitToSQLite(t *testing.T) {
	db := openDB(t)
	g := faker.New(faker.WithSeed(3))

	invoices, err := builder.Emit(builder.New[Invoice](g).Count(1), faker.SQLSink(db, "invoices"))
	if err != nil {
		t.Fatal(err)
	}
	inv := invoices[0]

	// Wire the FK by hand: For() recycles the parent's already-known ID onto
	// every generated child before Emit persists them.
	lines, err := builder.Emit(
		builder.For(builder.New[InvoiceLine](g), "InvoiceID", inv.ID).Count(3),
		faker.SQLSink(db, "invoice_lines"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 3 {
		t.Fatalf("want 3 lines, got %d", len(lines))
	}

	var invoiceCount, lineCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM invoices").Scan(&invoiceCount); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM invoice_lines WHERE invoice_id = ?", inv.ID).Scan(&lineCount); err != nil {
		t.Fatal(err)
	}
	if invoiceCount != 1 || lineCount != 3 {
		t.Fatalf("want 1 invoice / 3 lines in DB, got %d/%d", invoiceCount, lineCount)
	}
}

// --- 3b. Autoincrement primary key: written back via Emit's pkField ---

func TestEmitWritesBackAutoincrementPK(t *testing.T) {
	db := openDB(t)
	g := faker.New(faker.WithSeed(3))

	invoices, err := builder.Emit(builder.New[Invoice](g).Count(1), faker.SQLSink(db, "invoices"))
	if err != nil {
		t.Fatal(err)
	}
	inv := invoices[0]

	// LineItem.ID is `db:"-"`, so SQLite (not faker) assigns it. Passing
	// "ID" tells Emit to read it back via IDWriter after each insert.
	items, err := builder.Emit(
		builder.For(builder.New[LineItem](g), "InvoiceID", inv.ID).Count(3),
		faker.SQLSink(db, "line_items"),
		"ID",
	)
	if err != nil {
		t.Fatal(err)
	}
	for i, item := range items {
		if item.ID == 0 {
			t.Fatalf("item %d: want a real autoincrement id, got 0", i)
		}
	}
	if items[0].ID == items[1].ID || items[1].ID == items[2].ID {
		t.Fatalf("want distinct autoincrement ids, got %d/%d/%d", items[0].ID, items[1].ID, items[2].ID)
	}

	var dbID int
	if err := db.QueryRow("SELECT id FROM line_items WHERE id = ?", items[0].ID).Scan(&dbID); err != nil {
		t.Fatalf("id %d written back by Emit doesn't exist in the DB: %v", items[0].ID, err)
	}
}

// --- 3c. Same PK write-back, but via RETURNING instead of LastInsertId ---
//
// Most Postgres drivers don't populate sql.Result.LastInsertId at all, so
// WithReturning is the path that actually works there — combine it with
// faker.WithDialect(faker.Dollar) against a real Postgres DB. SQLite also
// supports RETURNING (3.35+), which is what lets this test prove the
// mechanism without a Postgres server on hand.
func TestEmitWithReturningClause(t *testing.T) {
	db := openDB(t)
	g := faker.New(faker.WithSeed(3))

	invoices, err := builder.Emit(builder.New[Invoice](g).Count(1), faker.SQLSink(db, "invoices"))
	if err != nil {
		t.Fatal(err)
	}
	inv := invoices[0]

	sink := faker.SQLSink(db, "line_items", faker.WithReturning("id"))
	items, err := builder.Emit(
		builder.For(builder.New[LineItem](g), "InvoiceID", inv.ID).Count(3),
		sink,
		"ID",
	)
	if err != nil {
		t.Fatal(err)
	}
	for i, item := range items {
		if item.ID == 0 {
			t.Fatalf("item %d: want a real id from RETURNING, got 0", i)
		}
	}
	if items[0].ID == items[1].ID || items[1].ID == items[2].ID {
		t.Fatalf("want distinct ids, got %d/%d/%d", items[0].ID, items[1].ID, items[2].ID)
	}

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM line_items WHERE invoice_id = ?", inv.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Fatalf("want 3 rows persisted, got %d", count)
	}
}

// --- 4. Atomic multi-table seed: WithTx + Attach for a pivot table ---

func TestWithTxAndAttach(t *testing.T) {
	db := openDB(t)
	g := faker.New(faker.WithSeed(4))

	err := faker.WithTx(db, func(tx faker.Execer) error {
		invoices, err := builder.Emit(builder.New[Invoice](g).Count(1), faker.SQLSink(tx, "invoices"))
		if err != nil {
			return err
		}
		inv := invoices[0]
		return faker.Attach(tx, "invoice_tags", "invoice_id", inv.ID,
			"tag_id", []any{1, 2, 3}, faker.Row{"added_by": "seed"})
	})
	if err != nil {
		t.Fatal(err)
	}

	var tagCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM invoice_tags").Scan(&tagCount); err != nil {
		t.Fatal(err)
	}
	if tagCount != 3 {
		t.Fatalf("want 3 pivot rows, got %d", tagCount)
	}
}

// --- 5. A failed transaction commits nothing ---

func TestWithTxRollsBackOnError(t *testing.T) {
	db := openDB(t)
	g := faker.New(faker.WithSeed(5))
	boom := sql.ErrTxDone // any non-nil error stands in for a real failure

	err := faker.WithTx(db, func(tx faker.Execer) error {
		if _, err := builder.Emit(builder.New[Invoice](g).Count(1), faker.SQLSink(tx, "invoices")); err != nil {
			return err
		}
		return boom
	})
	if err == nil {
		t.Fatal("want error from failed transaction")
	}

	var invoiceCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM invoices").Scan(&invoiceCount); err != nil {
		t.Fatal(err)
	}
	if invoiceCount != 0 {
		t.Fatalf("want rollback to leave 0 rows, got %d", invoiceCount)
	}
}
