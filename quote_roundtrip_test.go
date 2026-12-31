package env

import (
	"math/rand"
	"strings"
	"testing"
)

type quoteConfig struct {
	V    string
	Next string
}

// A value must come back as written, or be refused; it must not break the
// lines after it.
func TestMarshalStringKeepsAwkwardValues(t *testing.T) {
	for _, value := range []string{
		`cost$\`, `$\`, "\u00a0'x", "\vx", "x\f", "\xff\n\xfe",
		"it's `$HOME`", "$5\r\n", `a\'$HOME`,
	} {
		for _, raw := range []bool{false, true} {
			marshal, unmarshal := MarshalString, UnmarshalString
			if raw {
				marshal, unmarshal = MarshalStringRaw, UnmarshalStringRaw
			}
			s, err := marshal(quoteConfig{V: value, Next: "n"})
			if err != nil {
				t.Errorf("marshal %q (raw %v): %v", value, raw, err)
				continue
			}
			var got quoteConfig
			if err := unmarshal(s, &got); err != nil || got.V != value || got.Next != "n" {
				t.Errorf("%q (raw %v): wrote %q, read %+q, %v", value, raw, s, got, err)
			}
		}
	}
}

func TestMarshalStringRefusesValueItCannotKeep(t *testing.T) {
	for _, value := range []string{`$HOME\`, "$HOME\r\n"} {
		if s, err := MarshalString(quoteConfig{V: value}); err == nil {
			t.Errorf("%q written as %q, want an error", value, s)
		} else if !strings.HasPrefix(err.Error(), "V: ") {
			t.Errorf("%q: error does not name the key: %v", value, err)
		}
		s, err := MarshalStringRaw(quoteConfig{V: value})
		if err != nil {
			t.Fatal(err)
		}
		var got quoteConfig
		if err := UnmarshalStringRaw(s, &got); err != nil || got.V != value {
			t.Errorf("raw %q: got %q, %v", value, got.V, err)
		}
	}
}

func TestMarshalStringRandomRoundTrip(t *testing.T) {
	parts := []string{
		"a", " ", "\t", "\n", "\r", "\\", "'", "\"", "`", "$", "{", "}",
		"#", "=", ",", "\u00a0", "\xff", "\v",
	}
	rnd := rand.New(rand.NewSource(1))
	for i := 0; i < 20000; i++ {
		var b strings.Builder
		for n := rnd.Intn(7); n > 0; n-- {
			b.WriteString(parts[rnd.Intn(len(parts))])
		}
		value := b.String()

		s, err := MarshalString(quoteConfig{V: value, Next: "n"})
		if err != nil {
			if !hasReference(value) {
				t.Fatalf("%q refused: %v", value, err)
			}
		} else {
			var got quoteConfig
			if err := UnmarshalString(s, &got); err != nil || got.V != value || got.Next != "n" {
				t.Fatalf("%q: wrote %q, read %+q, %v", value, s, got, err)
			}
		}
	}
}
