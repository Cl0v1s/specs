package dmn

import (
	"slices"

	"github.com/Cl0v1s/specs/pkg/parser"
)

// column is an input of a table: either a goal, its cells telling whether it
// must hold, or the left side of comparisons, its cells holding the tests.
type column struct {
	text string
	test bool
}

// mirrored gives the operator comparing the sides the other way round.
var mirrored = map[string]string{">": "<", "<": ">", ">=": "=<", "=<": ">="}

// oriented puts the variable of a comparison on the left: 18 =< Age is Age >= 18.
func oriented(g goal) goal {
	if !parser.IsComparison(g.predicate) || g.predicate == "is" || isName(g.args[0]) || !isName(g.args[1]) {
		return g
	}
	if operator, ok := mirrored[g.predicate]; ok {
		g.predicate = operator
	}
	g.args = []string{g.args[1], g.args[0]}
	return g
}

// isName tells whether a side of a comparison is a variable alone.
func isName(side string) bool {
	return isVariable(side) && word.FindString(side) == side
}

// cell returns the column of a goal and what its row says there.
func cell(g goal) (column, string) {
	negated := g.negated
	g.negated = false
	if parser.IsComparison(g.predicate) && g.predicate != "is" {
		test := g.predicate + " " + g.args[1]
		if negated {
			test = `\+ ` + test
		}
		return column{g.args[0], true}, test
	}
	if negated {
		return column{g.String(), false}, "false"
	}
	return column{g.String(), false}, "true"
}

// bindings tells which goals of a clause only give values to variables: reading
// input data, or calculating. They test nothing, so they are not columns. known
// are the variables given to the decision.
func bindings(body []goal, known []string, isData func(goal) bool) []bool {
	result := make([]bool, len(body))
	bound := slices.Clone(known)
	for i, g := range body {
		if g.negated {
			continue
		}
		var variables []string
		switch {
		case g.predicate == "is":
			variables = g.args[:1]
		case parser.IsComparison(g.predicate):
			continue
		default:
			variables = g.args
		}
		for _, v := range variables {
			if isName(v) && v != "_" && !slices.Contains(bound, v) {
				bound = append(bound, v)
				result[i] = g.predicate == "is" || isData(g)
			}
		}
	}
	return result
}
