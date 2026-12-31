// Package specs turns the description of a process, written as Prolog facts,
// into a BPMN 2.0 diagram.
package pkg

import (
	_ "embed"
	"fmt"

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

// Generate validates the facts, then renders them as a BPMN 2.0 document,
// diagram included.
func Generate(fileContent string) (string, error) {
	if _, err := Interpreter(fileContent); err != nil {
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

	xml, err := bpmn.GenerateXML(nodes)
	if err != nil {
		return "", err
	}
	return string(xml), nil
}
