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
	for _, name := range []string{"simple.pl", "facts.pl", "events.pl", "newsletter.pl", "loan.pl"} {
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

// documentation/2 is written in the document, from facts and from rules.
func TestDocumentation(t *testing.T) {
	const facts = `node(a). node('B c').
link(a, 'B c', '').
documentation(a, 'It\'s the <start>.').
documentation(X, 'The end.') :- endEvent(X).
`
	xml, err := Generate(facts)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"<bpmn:documentation>It&#39;s the &lt;start&gt;.</bpmn:documentation>",
		"<bpmn:documentation>The end.</bpmn:documentation>",
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("missing %s in %s", want, xml)
		}
	}
	if _, err := Generate(facts + "documentation(ghost, 'x')."); err == nil {
		t.Error("documentation of an unknown node was accepted")
	}
}

// A business rule takes from 1 to 20 arguments, its name first.
func TestBusinessRuleArity(t *testing.T) {
	const base = "node(a). business_rule_task(t). link(a, t, '').\n"
	for _, rule := range []string{
		"business_rule(r) :- node(_).",
		"business_rule(r, X) :- node(X).",
		"business_rule(r, X, Y) :- link(X, Y, _).",
		"business_rule(r, X, Y, Z) :- link(X, Y, Z).",
		"business_rule(r, A, B, C, D, E, F, G, H, I, J, K, L, M, N, O, P, Q, R, S) :- node(A).",
	} {
		if _, err := Generate(base + "applies(r, t). documentation(r, 'Why.').\n" + rule); err != nil {
			t.Errorf("%s: %v", rule, err)
		}
		_, err := Generate(base + rule)
		for _, want := range []string{"business_rule_unapplied r", "business_rule_undocumented r"} {
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s: missing %s in %v", rule, want, err)
			}
		}
	}
}

// A process is described before there is any data for its rules.
func TestGenerateWithoutData(t *testing.T) {
	_, err := Generate(`
node(a). business_rule_task(t).
link(a, t, '').
applies(r, t).
documentation(r, 'why').
:- dynamic order/1.
business_rule(r, Order) :- order(Order).
`)
	if err != nil {
		t.Fatal(err)
	}
}

// any predicate of the file can be documented, the text being written in the DMN.
func TestPredicateDocumentation(t *testing.T) {
	facts := `
node(a).
business_rule_task(b).
link(a, b, '').
applies(r, b).
documentation(r, 'why').
documentation(paid, 'Money received.').
documentation(payment, 'What the bank says.').
payment(o1).
paid(O) :- payment(O).
business_rule(r, O) :- paid(O).
`
	xml, err := GenerateDMN(facts, "r")
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"Money received.", "What the bank says."} {
		if !strings.Contains(xml, "<description>"+text+"</description>") {
			t.Errorf("missing description %q", text)
		}
	}
}
