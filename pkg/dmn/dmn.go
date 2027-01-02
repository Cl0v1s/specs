// Package dmn describes business rules as DMN 1.3 decisions: a decision
// requirements diagram, and one decision table per predicate defined by rules.
//
// A clause is a line of a table, a goal is a column: "true", "false" when it is
// negated, "-" when the clause does not use it. A comparison heads its column
// with the variable, its cells holding the tests. The goals only giving values
// are no column. The predicates made of facts only are input data. The label of a decision or input data is the Prolog goal
// that queries it.
package dmn

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/Cl0v1s/specs/pkg/parser"
)

const ruleName = "business_rule"

// word matches quoted atoms, to be left alone, and the words of an expression.
var word = regexp.MustCompile(`'(?:\\.|[^'\\])*'|"(?:\\.|[^"\\])*"|\w+`)

type goal struct {
	negated   bool
	predicate string
	args      []string
}

func (g goal) String() string {
	if parser.IsComparison(g.predicate) {
		return g.args[0] + " " + g.predicate + " " + g.args[1]
	}
	if len(g.args) == 0 {
		return g.predicate
	}
	return g.predicate + "(" + strings.Join(g.args, ", ") + ")"
}

type clause struct {
	head goal
	body []goal
}

func toGoal(term parser.Term) (goal, bool) {
	switch t := term.(type) {
	case parser.Fact:
		return goal{predicate: t.Head.Label(), args: t.Args()}, true
	case parser.Not:
		g, ok := toGoal(t.Fact())
		g.negated = true
		return g, ok
	}
	return goal{}, false
}

func clauses(program parser.Program) []clause {
	result := []clause{}
	for _, term := range program.Terms {
		if rule, ok := term.(parser.Rule); ok {
			head, _ := toGoal(rule.Head())
			c := clause{head: head}
			for _, t := range rule.Body() {
				if g, ok := toGoal(t); ok {
					c.body = append(c.body, g)
				}
			}
			result = append(result, c)
		} else if head, ok := toGoal(term); ok {
			result = append(result, clause{head: head})
		}
	}
	return result
}

func isVariable(term string) bool {
	return term != "" && (term[0] == '_' || unicode.IsUpper(rune(term[0])))
}

func unquote(atom string) string {
	if len(atom) < 2 || (atom[0] != '\'' && atom[0] != '"') {
		return atom
	}
	return strings.ReplaceAll(atom[1:len(atom)-1], `\`+atom[:1], atom[:1])
}

// node is a decision, or input data when no clause defines it by a rule.
type node struct {
	id       string
	name     string
	fixed    []string // the first arguments of the goal, not parameters
	params   []string
	outputs  []int // the parameters given by the decision, constants in a head
	decision bool
	columns  []column
	rows     []row
	requires []*node
	notes    []string // the comparisons of its clauses, shown below it
	note     *node    // the place of that annotation in the graph
	noteOf   *node    // set for such a place, which is no element
	x, y     float64
}

type row struct {
	entries []string
	outputs []string
	body    []string // every goal of the clause, in order
}

func (n *node) label() string {
	args := append(slices.Clone(n.fixed), n.params...)
	predicate := n.name
	if len(n.fixed) > 0 {
		predicate = ruleName
	}
	return goal{predicate: predicate, args: args}.String()
}

// rename writes the variables of a clause after the parameters of its decision.
func rename(c clause, fixed int, params []string) []goal {
	names := map[string]string{}
	for i, arg := range c.head.args[fixed:] {
		if _, known := names[arg]; isVariable(arg) && arg != "_" && !known {
			names[arg] = params[i]
		}
	}
	body := make([]goal, 0, len(c.body))
	for _, g := range c.body {
		write := func(arg string) string {
			if name, ok := names[arg]; ok {
				return name
			} else if slices.Contains(params, arg) {
				// a local variable must not be mistaken for a parameter
				return arg + "_"
			}
			return arg
		}
		args := make([]string, len(g.args))
		for i, arg := range g.args {
			if parser.IsComparison(g.predicate) {
				// a side is an expression: its variables are renamed one by one
				args[i] = word.ReplaceAllStringFunc(arg, func(w string) string {
					if isVariable(w) {
						return write(w)
					}
					return w
				})
			} else {
				args[i] = write(arg)
			}
		}
		body = append(body, goal{g.negated, g.predicate, args})
	}
	return body
}

// build fills a node with the clauses defining it, and returns the goals they use.
func (n *node) build(defining []clause, arity int, isData func(goal) bool) []goal {
	for i := range arity {
		name := fmt.Sprintf("arg%d", i+1)
		for _, c := range defining {
			if arg := c.head.args[len(n.fixed)+i]; isVariable(arg) && arg != "_" {
				name = arg
				break
			}
		}
		if slices.Contains(n.params, name) {
			name = fmt.Sprintf("%s%d", name, i+1)
		}
		n.params = append(n.params, name)
		if slices.ContainsFunc(defining, func(c clause) bool { return !isVariable(c.head.args[len(n.fixed)+i]) }) {
			n.outputs = append(n.outputs, i)
		}
	}
	// a business rule is a decision even when it is made of facts only
	n.decision = len(n.fixed) > 0 || slices.ContainsFunc(defining, func(c clause) bool { return len(c.body) > 0 })
	if !n.decision {
		return nil
	}
	// the parameters the decision is given, as opposed to those it gives
	known := []string{}
	for i, param := range n.params {
		if !slices.Contains(n.outputs, i) {
			known = append(known, param)
		}
	}
	used := []goal{}
	rows := []map[int]string{}
	for _, c := range defining {
		body := rename(c, len(n.fixed), n.params)
		binds := bindings(body, known, isData)
		cells := map[int]string{}
		line := row{}
		for i, g := range body {
			g = oriented(g)
			written := g.String()
			if g.negated {
				written = `\+ ` + written
			}
			line.body = append(line.body, written)
			if parser.IsComparison(g.predicate) {
				if !slices.Contains(n.notes, written) {
					n.notes = append(n.notes, written)
				}
			} else {
				// a comparison requires nothing, every other goal does
				used = append(used, g)
			}
			if binds[i] {
				continue
			}
			// a clause testing a value twice takes two columns
			wanted, value := cell(g)
			for j := 0; ; j++ {
				if j == len(n.columns) {
					n.columns = append(n.columns, wanted)
				}
				if n.columns[j] == wanted {
					if held, taken := cells[j]; !taken || held == value {
						cells[j] = value
						break
					}
				}
			}
		}
		rows = append(rows, cells)
		n.rows = append(n.rows, line)
	}
	for r, c := range defining {
		line := n.rows[r]
		line.entries = make([]string, len(n.columns))
		for i := range n.columns {
			line.entries[i] = "-"
			if value, ok := rows[r][i]; ok {
				line.entries[i] = value
			}
		}
		for _, i := range n.outputs {
			value := c.head.args[len(n.fixed)+i]
			if !isVariable(value) {
				value = fmt.Sprintf("%q", unquote(value))
			}
			line.outputs = append(line.outputs, value)
		}
		n.rows[r] = line
	}
	return used
}

// requirements returns the nodes of the business rules, required ones included.
func requirements(all []clause, rules []string) ([]*node, error) {
	defining := func(predicate string, arity int) []clause {
		return slices.DeleteFunc(slices.Clone(all), func(c clause) bool {
			return c.head.predicate != predicate || len(c.head.args) != arity
		})
	}
	// input data: a predicate no rule defines
	isData := func(g goal) bool {
		return g.predicate != ruleName && !slices.ContainsFunc(defining(g.predicate, len(g.args)),
			func(c clause) bool { return len(c.body) > 0 })
	}
	nodes := []*node{}
	known := map[string]*node{}
	type pending struct {
		node  *node
		goals []goal
	}
	queue := []pending{}
	for _, rule := range rules {
		arities := []int{}
		matches := func(c clause) bool {
			return c.head.predicate == ruleName && len(c.head.args) > 0 && unquote(c.head.args[0]) == rule
		}
		for _, c := range all {
			if matches(c) && !slices.Contains(arities, len(c.head.args)) {
				arities = append(arities, len(c.head.args))
			}
		}
		if len(arities) == 0 {
			return nil, fmt.Errorf("unknown business rule: %s", rule)
		}
		for _, arity := range arities {
			found := slices.DeleteFunc(defining(ruleName, arity), func(c clause) bool { return !matches(c) })
			n := &node{id: fmt.Sprintf("rule_%s_%d", identifier(rule), arity-1), name: rule, fixed: []string{found[0].head.args[0]}}
			nodes = append(nodes, n)
			queue = append(queue, pending{n, n.build(found, arity-1, isData)})
		}
	}
	for i := 0; i < len(queue); i++ {
		current := queue[i]
		for _, g := range current.goals {
			key := fmt.Sprintf("%s/%d", g.predicate, len(g.args))
			required, ok := known[key]
			if !ok {
				required = &node{id: fmt.Sprintf("predicate_%s_%d", identifier(g.predicate), len(g.args)), name: g.predicate}
				found := defining(g.predicate, len(g.args))
				goals := []goal{}
				if len(found) > 0 {
					goals = required.build(found, len(g.args), isData)
				} else {
					// a predicate of the vocabulary: nothing in the file defines it
					for j := range g.args {
						required.params = append(required.params, fmt.Sprintf("arg%d", j+1))
					}
				}
				known[key] = required
				nodes = append(nodes, required)
				queue = append(queue, pending{required, goals})
			}
			if !slices.Contains(current.node.requires, required) {
				current.node.requires = append(current.node.requires, required)
			}
		}
	}
	acyclic(nodes)
	return nodes, nil
}

// acyclic drops the requirements closing a cycle, DMN does not allow them: a
// recursive predicate still shows the goal in its table.
func acyclic(nodes []*node) {
	done, path := map[*node]bool{}, map[*node]bool{}
	var visit func(n *node)
	visit = func(n *node) {
		path[n] = true
		n.requires = slices.DeleteFunc(n.requires, func(required *node) bool {
			if path[required] {
				return true
			}
			if !done[required] {
				visit(required)
			}
			return false
		})
		path[n] = false
		done[n] = true
	}
	for _, n := range nodes {
		if !done[n] {
			visit(n)
		}
	}
}

// identifier keeps what an XML id accepts.
func identifier(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			return r
		}
		return '_'
	}, name)
}

// Generate renders the business rules of a program, and what they require, as a
// DMN document, diagram included. documentation gives the texts by name.
func Generate(program parser.Program, rules []string, documentation map[string][]string) ([]byte, error) {
	nodes, err := requirements(clauses(program), rules)
	if err != nil {
		return nil, err
	}
	layout(nodes)
	return document(nodes, documentation)
}
