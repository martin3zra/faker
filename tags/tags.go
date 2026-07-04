// Package tags parses struct `fake:"..."` tags into a normalized, neutral Tag
// value. The parser is deliberately independent of the generation engine and of
// reflection so the same directive set can be produced from other front-ends
// (for example YAML). New directives can be added without breaking callers:
// unknown key=value pairs are preserved in Extra rather than rejected.
package tags

import (
	"fmt"
	"strconv"
	"strings"
)

// Key is the struct-tag key this package reads.
const Key = "fake"

// Range is an inclusive numeric bound parsed from a between=min,max directive.
type Range struct {
	Min, Max float64
}

// Tag is the normalized result of parsing one struct-tag value. Zero values
// mean "unset" except where noted.
type Tag struct {
	Skip       bool              // tag was "-"
	Provider   string            // explicit provider key, "" if none
	OneOf      []string          // oneof=a,b,c
	Between    *Range            // between=min,max
	Len        int               // len=N, 0 = unset
	Nullable   int               // nullable=PCT, -1 = unset
	Unique     bool              // unique flag present
	Default    string            // default=...
	DefaultSet bool              // whether default was given (Default may be "")
	Regexp     string            // regexp=...
	Extra      map[string]string // unrecognized key=value pairs (forward-compat)
}

// knownFlags are bare tokens (no '=') with a fixed meaning.
var knownFlags = map[string]bool{"unique": true}

// listKeys take comma-separated values, so a following bare token is a
// continuation of the value rather than a new token.
var listKeys = map[string]bool{"between": true, "oneof": true}

// Parse parses a single `fake:"..."` tag value into a Tag. An empty value
// yields the zero Tag (generate by type). Returns an error for malformed
// numeric directives.
func Parse(raw string) (Tag, error) {
	t := Tag{Nullable: -1}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return t, nil
	}
	if raw == "-" {
		t.Skip = true
		return t, nil
	}

	tokens := tokenize(raw)
	for _, tok := range tokens {
		key, val, hasEq := strings.Cut(tok, "=")
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)

		if !hasEq {
			switch {
			case knownFlags[key]:
				if key == "unique" {
					t.Unique = true
				}
			case t.Provider == "":
				t.Provider = key
			default:
				return t, fmt.Errorf("tags: unexpected token %q in %q", key, raw)
			}
			continue
		}

		if err := t.applyKV(key, val); err != nil {
			return t, fmt.Errorf("tags: %w (in %q)", err, raw)
		}
	}
	return t, nil
}

func (t *Tag) applyKV(key, val string) error {
	switch key {
	case "between":
		min, max, ok := strings.Cut(val, ",")
		if !ok {
			return fmt.Errorf("between requires two values, got %q", val)
		}
		lo, err := strconv.ParseFloat(strings.TrimSpace(min), 64)
		if err != nil {
			return fmt.Errorf("between min %q: %v", min, err)
		}
		hi, err := strconv.ParseFloat(strings.TrimSpace(max), 64)
		if err != nil {
			return fmt.Errorf("between max %q: %v", max, err)
		}
		t.Between = &Range{Min: lo, Max: hi}
	case "min":
		f, err := strconv.ParseFloat(val, 64)
		if err != nil {
			return fmt.Errorf("min %q: %v", val, err)
		}
		if t.Between == nil {
			t.Between = &Range{}
		}
		t.Between.Min = f
	case "max":
		f, err := strconv.ParseFloat(val, 64)
		if err != nil {
			return fmt.Errorf("max %q: %v", val, err)
		}
		if t.Between == nil {
			t.Between = &Range{}
		}
		t.Between.Max = f
	case "len":
		n, err := strconv.Atoi(val)
		if err != nil || n < 0 {
			return fmt.Errorf("len %q must be a non-negative integer", val)
		}
		t.Len = n
	case "nullable":
		n, err := strconv.Atoi(val)
		if err != nil || n < 0 || n > 100 {
			return fmt.Errorf("nullable %q must be 0..100", val)
		}
		t.Nullable = n
	case "oneof":
		t.OneOf = splitList(val)
	case "default":
		t.Default = val
		t.DefaultSet = true
	case "provider":
		t.Provider = val
	case "regexp":
		t.Regexp = val
	default:
		if t.Extra == nil {
			t.Extra = map[string]string{}
		}
		t.Extra[key] = val
	}
	return nil
}

// tokenize splits a tag value on commas, then rejoins bare continuation tokens
// onto the preceding list-valued token (so between=18,65 and oneof=a,b survive
// while password,len=32 stays two tokens).
func tokenize(raw string) []string {
	parts := strings.Split(raw, ",")
	var tokens []string
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if i > 0 && !strings.Contains(p, "=") && !knownFlags[p] {
			if n := len(tokens); n > 0 && isListToken(tokens[n-1]) {
				tokens[n-1] += "," + p
				continue
			}
		}
		tokens = append(tokens, p)
	}
	return tokens
}

func isListToken(tok string) bool {
	key, _, _ := strings.Cut(tok, "=")
	return listKeys[strings.TrimSpace(key)]
}

func splitList(val string) []string {
	raw := strings.Split(val, ",")
	out := make([]string, 0, len(raw))
	for _, s := range raw {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}
