package pkg

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestGenerateDMN(t *testing.T) {
	result, err := GenerateDMN(readExample(t, "newsletter.pl"), "user_can_subscribe")
	if err != nil {
		t.Fatal(err)
	}
	if err := xml.Unmarshal([]byte(result), new(struct{})); err != nil {
		t.Fatalf("not XML: %v", err)
	}
	for _, want := range []string{
		`label="business_rule(user_can_subscribe, User, Newsletter)"`,
		`<decision id="predicate_missing_plan_2"`,
		`<inputData id="predicate_email_verified_1"`,
		`<text>subscribed(User, Newsletter)</text>`,
		`<text>false</text>`,
		`dmnElementRef="requirement_rule_user_can_subscribe_2_predicate_active_1"`,
	} {
		if !strings.Contains(result, want) {
			t.Errorf("missing %s", want)
		}
	}
}

// A constant in a head is an output, each clause a line of the table.
func TestGenerateDMNOutputs(t *testing.T) {
	result, err := GenerateDMN(`
node(a). business_rule_task(t).
link(a, t, '').
applies(r, t).
documentation(r, 'why').
:- dynamic n/1, even/1.
n(one).
business_rule(r, X, odd) :- n(X), \+ even(X).
business_rule(r, X, even) :- n(X), even(X).
`, "r")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`hitPolicy="COLLECT"`, `<text>&#34;odd&#34;</text>`, `<text>&#34;even&#34;</text>`} {
		if !strings.Contains(result, want) {
			t.Errorf("missing %s in %s", want, result)
		}
	}
}

func TestGenerateDMNUnknownRule(t *testing.T) {
	if _, err := GenerateDMN(readExample(t, "simple.pl"), "nothing"); err == nil {
		t.Fatal("an unknown rule was accepted")
	}
}
