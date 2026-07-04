package tags_test

import (
	"reflect"
	"testing"

	"github.com/martin3zra/faker/tags"
)

func TestParseEmptyAndSkip(t *testing.T) {
	if got, _ := tags.Parse(""); got.Provider != "" || got.Skip {
		t.Fatalf("empty tag = %+v", got)
	}
	if got, _ := tags.Parse("-"); !got.Skip {
		t.Fatal("- should skip")
	}
}

func TestParseProvider(t *testing.T) {
	got, err := tags.Parse("email")
	if err != nil || got.Provider != "email" {
		t.Fatalf("got %+v err %v", got, err)
	}
}

func TestParseBetween(t *testing.T) {
	got, err := tags.Parse("between=18,65")
	if err != nil || got.Between == nil || got.Between.Min != 18 || got.Between.Max != 65 {
		t.Fatalf("between parse: %+v err %v", got, err)
	}
}

func TestParseProviderPlusLen(t *testing.T) {
	got, err := tags.Parse("password,len=32")
	if err != nil || got.Provider != "password" || got.Len != 32 {
		t.Fatalf("got %+v err %v", got, err)
	}
}

func TestParseOneOf(t *testing.T) {
	got, err := tags.Parse("oneof=active,pending,closed")
	if err != nil || !reflect.DeepEqual(got.OneOf, []string{"active", "pending", "closed"}) {
		t.Fatalf("oneof: %+v err %v", got, err)
	}
}

func TestParseUniqueFlag(t *testing.T) {
	got, _ := tags.Parse("email,unique")
	if got.Provider != "email" || !got.Unique {
		t.Fatalf("unique: %+v", got)
	}
}

func TestParseNullable(t *testing.T) {
	got, err := tags.Parse("name,nullable=30")
	if err != nil || got.Provider != "name" || got.Nullable != 30 {
		t.Fatalf("nullable: %+v err %v", got, err)
	}
	if _, err := tags.Parse("nullable=200"); err == nil {
		t.Fatal("nullable>100 should error")
	}
}

func TestParseDefault(t *testing.T) {
	got, _ := tags.Parse("default=hello")
	if !got.DefaultSet || got.Default != "hello" {
		t.Fatalf("default: %+v", got)
	}
}

func TestParseUnknownKVGoesToExtra(t *testing.T) {
	got, err := tags.Parse("email,weird=42")
	if err != nil || got.Extra["weird"] != "42" {
		t.Fatalf("extra: %+v err %v", got, err)
	}
}

func TestParseBadNumbersError(t *testing.T) {
	for _, in := range []string{"between=x,2", "len=-1", "between=1"} {
		if _, err := tags.Parse(in); err == nil {
			t.Errorf("expected error for %q", in)
		}
	}
}
