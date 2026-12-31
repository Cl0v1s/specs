// Package specs turns the description of a process, written as Prolog facts,
// into a BPMN 2.0 diagram.
package pkg

import (
	_ "embed"
	"encoding/xml"
	"fmt"
	"slices"

	"github.com/Cl0v1s/specs/pkg/bpmn"
	"github.com/Cl0v1s/specs/pkg/lexer"
	"github.com/Cl0v1s/specs/pkg/parser"
	"github.com/ichiban/prolog"
)

// prelude defines what bpmn.pl needs and the Go interpreter lacks.
// Tables are ignored: error/2 does not use any tabled predicate, but a query
// on a recursive one (reachable/2...) may not terminate here, use swipl instead.
const prelude = `
:- op(1150, fx, [dynamic, discontiguous, multifile, table]).
table(_).
dif(X, Y) :- X \== Y.
`

// vocabulary holds the BPMN predicates and the validity rules.
//
//go:embed bpmn.pl
var vocabulary string

type DeclaredRules struct {
	Rules []DeclaredRule `xml:"DeclaredRule"`
}

type DeclaredRule struct {
	Name string   `xml:"name,attr"`
	Args []string `xml:"arg"`
}

// Interpreter validates the facts and returns a Prolog interpreter loaded with
// them and with the BPMN vocabulary. The error lists every broken rule.
func Interpreter(fileContent string) (*prolog.Interpreter, error) {
	// check if prolog program is valid
	pr := prolog.New(nil, nil)
	err := pr.Exec(prelude)
	if err != nil {
		return nil, err
	}
	err = pr.Exec(vocabulary + "\n" + fileContent)
	if err != nil {
		return nil, err
	}
	solutions, err := pr.Query(`error(Kind, X).`)
	if err != nil {
		return nil, err
	}
	defer solutions.Close()
	errors := ""
	for solutions.Next() {
		// there is something wrong with the file
		var bpmnError struct {
			Kind string
			X    string
		}
		err = solutions.Scan(&bpmnError)
		if err != nil {
			return nil, err
		}
		errors += fmt.Sprintf("%s %s\n", bpmnError.Kind, bpmnError.X)
	}
	err = solutions.Err()
	if err != nil {
		return nil, err
	}
	if len(errors) > 0 {
		return nil, fmt.Errorf("invalid program\n%s", errors)
	}
	return pr, nil
}

func getAll[T any](solutions *prolog.Solutions) ([]T, error) {
	result := make([]T, 0)
	for solutions.Next() {
		var s T
		if err := solutions.Scan(&s); err != nil {
			return nil, err
		}
		result = append(result, s)
	}
	return result, nil
}

func BusinessRules(fileContent string) (*string, error) {
	pr, err := Interpreter(fileContent)
	if err != nil {
		return nil, err
	}
	solutions, err := pr.Query(`declared_rule(Name, Args).`)
	if err != nil {
		return nil, err
	}
	defer solutions.Close()
	declaredRules, err := getAll[DeclaredRule](solutions)
	if err != nil {
		return nil, err
	}
	rules := DeclaredRules{Rules: declaredRules}
	result, err := xml.Marshal(rules)
	r := string(result)
	return &r, err
}

// documentation returns the texts of documentation/2 by node, whether they are
// stated by facts or deduced by rules.
func documentation(pr *prolog.Interpreter) (map[string][]string, error) {
	solutions, err := pr.Query(`documentation(X, Text).`)
	if err != nil {
		return nil, err
	}
	defer solutions.Close()
	result := map[string][]string{}
	for solutions.Next() {
		var s struct {
			X    string
			Text string
		}
		if err := solutions.Scan(&s); err != nil {
			return nil, err
		}
		// a rule may give the same text twice
		if !slices.Contains(result[s.X], s.Text) {
			result[s.X] = append(result[s.X], s.Text)
		}
	}
	return result, solutions.Err()
}

// Generate validates the facts, then renders them as a BPMN 2.0 document,
// diagram included.
func Generate(fileContent string) (string, error) {
	interpreter, err := Interpreter(fileContent)
	if err != nil {
		return "", err
	}
	docs, err := documentation(interpreter)
	if err != nil {
		return "", err
	}

	// prolog progam is valid we can parse it to build a diagram
	lexer := lexer.Init()
	// create the token stream
	stream := lexer.ParseString(fileContent)
	defer stream.Close()

	program, err := parser.Parse(stream)
	if err != nil {
		return "", err
	}
	nodes, err := bpmn.Build(program)
	if err != nil {
		return "", err
	}

	xml, err := bpmn.GenerateXML(nodes, docs)
	if err != nil {
		return "", err
	}
	return string(xml), nil
}
