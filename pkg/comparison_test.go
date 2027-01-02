package pkg

import (
	"strings"
	"testing"
)

const comparisons = `
node(a). business_rule_task(t).
link(a, t, '').
applies(r, t).
documentation(r, 'why').
:- dynamic age/2.
age(alice, 30). age(bob, 12).
business_rule(r, Who) :-
  age(Who, Years), % in years
  Years >= 18, Double is Years * 2 + 1, \+ Double > 100, (Years =\= 40), Who \= carol.
business_rule(r, Who) :- age(Who, Years), Years < 10.5.
limit(X) :- X =< 18.`

func TestComparisons(t *testing.T) {
	if _, err := Generate(comparisons); err != nil {
		t.Fatal(err)
	}
	result, err := GenerateDMN(comparisons, "r")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		// the variable heads the column, the test is in the cell
		`<text>Years</text>`, `<text>&gt;= 18</text>`, `<text>\+ &gt; 100</text>`,
		`<text>=\= 40</text>`, `<text>\= carol</text>`, `<text>&lt; 10.5</text>`,
		// the calculation is kept with the clause, and tests nothing
		`Double is Years * 2 + 1`,
	} {
		if !strings.Contains(result, want) {
			t.Errorf("missing %s in %s", want, result)
		}
	}
	for _, unwanted := range []string{`<text>age(Who, Years)</text>`, `<text>Double is Years * 2 + 1</text>`} {
		if strings.Contains(result, unwanted) {
			t.Errorf("a binding is a column: %s", unwanted)
		}
	}
	// the comparisons are written next to the decision
	for _, want := range []string{`<textAnnotation id="note_rule_r_1">`, `<association id="association_rule_r_1">`, `\+ Double &gt; 100`} {
		if !strings.Contains(result, want) {
			t.Errorf("missing %s in %s", want, result)
		}
	}
	answers, err := Query(comparisons, `business_rule(r, U).`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(answers, "alice") || strings.Contains(answers, "bob") {
		t.Errorf("unexpected answers: %s", answers)
	}
}
