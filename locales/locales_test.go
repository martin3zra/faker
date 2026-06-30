package locales_test

import (
	"testing"

	"github.com/martin3zra/faker/locales"
)

func TestLoadEnglishBase(t *testing.T) {
	d, err := locales.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.List("first_name")) == 0 {
		t.Fatal("en first_name list empty")
	}
}

func TestEmptyTagIsEnglish(t *testing.T) {
	d, err := locales.Load("")
	if err != nil || d.Tag() != "en" {
		t.Fatalf("empty tag -> %q err=%v, want en", d.Tag(), err)
	}
}

func TestUnknownTagFallsBack(t *testing.T) {
	d, err := locales.Load("zz")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.List("first_name")) == 0 {
		t.Fatal("unknown locale did not fall back to English data")
	}
}

func TestPartialLocaleFallsBackPerKey(t *testing.T) {
	es, err := locales.Load("es")
	if err != nil {
		t.Fatal(err)
	}
	// es.json defines first_name but not lorem_word; the latter must fall back.
	if len(es.List("first_name")) == 0 {
		t.Fatal("es first_name should be populated from es.json")
	}
	if len(es.List("lorem_word")) == 0 {
		t.Fatal("missing es key should fall back to English")
	}
}

func TestUnknownKeyIsNil(t *testing.T) {
	d, _ := locales.Load("en")
	if d.List("no_such_key") != nil {
		t.Fatal("unknown key should return nil")
	}
}

func TestCacheReturnsSamePointer(t *testing.T) {
	a, _ := locales.Load("en")
	b, _ := locales.Load("en")
	if a != b {
		t.Fatal("Load should cache and return the same *Data")
	}
}
