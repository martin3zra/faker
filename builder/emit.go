package builder

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/martin3zra/faker"
)

// Emit builds the factory's values (honoring Count) and writes each as a row to
// sink, returning the built values so callers can wire relations. It converts
// each value with faker.ToRow, so only scalar columns are persisted; relations
// (Has/For) are persisted by emitting the related factories separately.
//
// Emit is a free function because Go methods cannot add the sink-agnostic type
// parameter cleanly alongside T. Compose it with any faker.Sink:
//
//	users, err := builder.Emit(userFactory.Count(10), faker.SQLSink(db, "users"))
//
// Pass pkField to have the database-assigned id (via faker.IDWriter) written
// back onto that field of each built value after it's persisted — for an
// autoincrement primary key, the real value doesn't exist until the row is
// inserted. sink must implement faker.IDWriter (faker.SQLSink does, for
// drivers that populate sql.Result.LastInsertId). Omit pkField to leave the
// struct's own value untouched, exactly as before:
//
//	users, err := builder.Emit(userFactory.Count(10), faker.SQLSink(db, "users"), "ID")
func Emit[T any](f *Factory[T], sink faker.Sink, pkField ...string) ([]T, error) {
	vals, err := f.Many()
	if err != nil {
		return nil, err
	}

	var idw faker.IDWriter
	var field string
	if len(pkField) > 0 && pkField[0] != "" {
		field = pkField[0]
		w, ok := sink.(faker.IDWriter)
		if !ok {
			return nil, fmt.Errorf("builder: emit: sink %T cannot write back %q: not an IDWriter", sink, field)
		}
		idw = w
	}

	if err := sink.Open(faker.Schema{Entity: typeName[T]()}); err != nil {
		return nil, err
	}
	for i := range vals {
		row, err := faker.ToRow(vals[i])
		if err != nil {
			_ = sink.Close()
			return nil, err
		}
		if err := sink.Write(row); err != nil {
			_ = sink.Close()
			return nil, err
		}
		if idw != nil {
			id, err := idw.LastInsertID()
			if err != nil {
				_ = sink.Close()
				return nil, fmt.Errorf("builder: emit: last insert id: %w", err)
			}
			if err := setPK(&vals[i], field, id); err != nil {
				_ = sink.Close()
				return nil, fmt.Errorf("builder: emit: writing %q back: %w", field, err)
			}
		}
	}
	if err := sink.Close(); err != nil {
		return vals, err
	}
	return vals, nil
}

func typeName[T any]() string {
	return reflect.TypeFor[T]().Name()
}

// setPK writes a database-assigned id onto the named (case-insensitive)
// integer field of *T. Unlike setField, it only accepts integer kinds:
// reflect would happily "convert" an int64 into a string field by treating it
// as a Unicode code point, silently corrupting the value instead of failing.
func setPK[T any](pv *T, name string, id int64) error {
	rv := reflect.ValueOf(pv).Elem()
	fv := rv.FieldByNameFunc(func(n string) bool { return strings.EqualFold(n, name) })
	if !fv.IsValid() {
		return fmt.Errorf("no field %q on %T", name, *pv)
	}
	if !fv.CanSet() {
		return fmt.Errorf("field %q is not settable", name)
	}
	switch fv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		fv.SetInt(id)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		fv.SetUint(uint64(id))
	default:
		return fmt.Errorf("field %q must be an integer type to receive a database id, got %s", name, fv.Type())
	}
	return nil
}
