package faker

import (
	"database/sql"
	"fmt"
	"maps"
)

// TxBeginner is the subset of *sql.DB needed to start a transaction. *sql.DB
// satisfies it; so does any pool wrapper that exposes Begin.
type TxBeginner interface {
	Begin() (*sql.Tx, error)
}

// WithTx runs fn inside a database transaction, passing the transaction as an
// Execer. It commits if fn returns nil, otherwise rolls back and returns fn's
// error. Use it to make a multi-table seed atomic:
//
//	err := faker.WithTx(db, func(tx faker.Execer) error {
//	    if _, err := builder.Emit(companies, faker.SQLSink(tx, "companies")); err != nil {
//	        return err
//	    }
//	    _, err := builder.Emit(orders, faker.SQLSink(tx, "orders"))
//	    return err
//	})
func WithTx(db TxBeginner, fn func(Execer) error) (err error) {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()
	if err = fn(tx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("faker: rollback after %v: %w", err, rbErr)
		}
		return err
	}
	return tx.Commit()
}

// Attach inserts many-to-many pivot rows into table via exec: one row per
// rightID, each combining leftCol=leftID, rightCol=rightID, and any shared attrs
// (e.g. a role or a "current" flag). It mirrors Laravel's attach with pivot
// attributes.
//
//	faker.Attach(tx, "company_user", "company_id", companyID,
//	    "user_id", userIDs, faker.Row{"role": "supervisor"})
func Attach(exec Execer, table, leftCol string, leftID any, rightCol string, rightIDs []any, attrs Row, opts ...SQLOption) error {
	sink := SQLSink(exec, table, opts...)
	if err := sink.Open(Schema{Entity: table}); err != nil {
		return err
	}
	for _, rid := range rightIDs {
		row := Row{leftCol: leftID, rightCol: rid}
		maps.Copy(row, attrs)
		if err := sink.Write(row); err != nil {
			_ = sink.Close()
			return err
		}
	}
	return sink.Close()
}
