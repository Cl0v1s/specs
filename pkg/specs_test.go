package pkg

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func readExample(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("../examples/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestValidExamples(t *testing.T) {
	for _, name := range []string{"simple.pl", "facts.pl", "events.pl"} {
		xml, err := Generate(readExample(t, name))
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if !strings.Contains(xml, "<bpmn:definitions") {
			t.Errorf("%s: no BPMN document", name)
		}
	}
}

func TestInvalidExample(t *testing.T) {
	xml, err := Generate(readExample(t, "invalid.pl"))
	if err == nil || xml != "" {
		t.Fatal("invalid facts were accepted")
	}
	for _, want := range []string{"bad_format prepare", "unknown_reference ghost", "throw_event_writes_data order_sent"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %s in %v", want, err)
		}
	}
}

// Valid Prolog that cannot be drawn must return an error, not panic.
func TestUnsupportedFacts(t *testing.T) {
	const base = "node(a). node(b). link(a, b, '').\n"
	for _, facts := range []string{
		"task(a, b).",
		"calls(a).",
		"foo([a, b]).",
		"foo(X) :- X == a.",
		"foo(bar(a)).",
		"foo.",
	} {
		if _, err := Generate(base + facts); err == nil {
			t.Errorf("no error for %s", facts)
		} else {
			t.Logf("%s => %v", facts, err)
		}
	}
	if _, err := Generate("node(a"); err == nil {
		t.Error("no error for a syntax error")
	}
}

// Facts that are not in the vocabulary do not change the diagram.
func TestUnknownFacts(t *testing.T) {
	const base = "xor(a). task(b). node(c). link(b, a, ''). link(a, c, '').\n"
	want, err := Generate(base)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Generate(base + "order(o1). order(a). price(o1, 10). a(b, c, d, e).")
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Error("unknown facts are drawn")
	}
}

// The errors of bpmn.pl are all reported on invalid.pl.
func TestEveryError(t *testing.T) {
	_, err := Generate(readExample(t, "invalid.pl"))
	if err == nil {
		t.Fatal("invalid facts were accepted")
	}
	for _, m := range regexp.MustCompile(`(?m)^error\((\w+),`).FindAllStringSubmatch(vocabulary, -1) {
		if !strings.Contains(err.Error(), m[1]+" ") {
			t.Errorf("%s is not reported", m[1])
		}
	}
}
