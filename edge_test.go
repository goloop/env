package env

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Whitespace and then a '#' after the '=' is a comment, not a value.
func TestCommentInPlaceOfValue(t *testing.T) {
	src := strings.Join([]string{
		"EMPTY=             # an empty value is valid",
		"TAB=\t# note",
		"BARE= #",
		"COLOR=#fff",
		"SPACED_COLOR=#fff # the colour",
		"TOKEN=abc#123",
		"WORD=abc #123",
		"QUOTED=\"# kept\" # dropped",
		"NEXT=1",
	}, "\n")

	got, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]string{
		"EMPTY": "", "TAB": "", "BARE": "", "COLOR": "#fff", "SPACED_COLOR": "#fff",
		"TOKEN": "abc#123", "WORD": "abc", "QUOTED": "# kept", "NEXT": "1",
	}
	if len(got) != len(want) {
		t.Fatalf("got %q", got)
	}
	for k, v := range want {
		if g, ok := got[k]; !ok || g != v {
			t.Errorf("%s = %q (set: %v), want %q", k, g, ok, v)
		}
	}
}

// What is written for a value that starts with '#' reads back the same.
func TestHashValueRoundTrip(t *testing.T) {
	type config struct {
		Color string `env:"COLOR"`
		Note  string `env:"NOTE"`
		Empty string `env:"EMPTY"`
	}

	in := config{Color: "#fff", Note: " # not a comment"}
	text, err := MarshalString(in)
	if err != nil {
		t.Fatal(err)
	}

	var out config
	if err := UnmarshalString(text, &out); err != nil {
		t.Fatalf("%v\n%s", err, text)
	}
	if out != in {
		t.Errorf("read back %+v from:\n%s", out, text)
	}
}

// A byte order mark at the start of a file is not part of the first key.
func TestByteOrderMark(t *testing.T) {
	const bom = "\ufeff"

	got, err := Parse(strings.NewReader(bom + "FIRST=1\nSECOND=2\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got["FIRST"] != "1" || got["SECOND"] != "2" || len(got) != 2 {
		t.Errorf("got %q", got)
	}

	// A file of nothing but the mark, and one that starts with a comment.
	for _, src := range []string{bom, bom + "\n", bom + "# comment\nK=v", bom + "\r\nK=v"} {
		if _, err := Parse(strings.NewReader(src)); err != nil {
			t.Errorf("Parse(%q): %v", src, err)
		}
	}

	// The mark is skipped only where a file starts.
	if _, err := Parse(strings.NewReader("A=1\n" + bom + "B=2")); err == nil {
		t.Error("a mark in the middle of a file passed as part of a key")
	}

	// A multi-line value on the first line.
	got, err = Parse(strings.NewReader(bom + "PEM=\"one\ntwo\"\nK=v"))
	if err != nil || got["PEM"] != "one\ntwo" || got["K"] != "v" {
		t.Errorf("got %q, %v", got, err)
	}

	// The same through a file and the environment.
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(bom+"ENV_BOM_FIRST=one\r\nENV_BOM_SECOND=two\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		os.Unsetenv("ENV_BOM_FIRST")
		os.Unsetenv("ENV_BOM_SECOND")
	})
	if err := Load(path); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("ENV_BOM_FIRST") != "one" || os.Getenv("ENV_BOM_SECOND") != "two" {
		t.Errorf("loaded %q, %q", os.Getenv("ENV_BOM_FIRST"), os.Getenv("ENV_BOM_SECOND"))
	}
}
