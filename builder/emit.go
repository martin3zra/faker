package builder

import (
	"reflect"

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
func Emit[T any](f *Factory[T], sink faker.Sink) ([]T, error) {
	vals, err := f.Many()
	if err != nil {
		return nil, err
	}
	if err := sink.Open(faker.Schema{Entity: typeName[T]()}); err != nil {
		return nil, err
	}
	for _, v := range vals {
		row, err := faker.ToRow(v)
		if err != nil {
			_ = sink.Close()
			return nil, err
		}
		if err := sink.Write(row); err != nil {
			_ = sink.Close()
			return nil, err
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
