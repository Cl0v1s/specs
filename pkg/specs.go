// Package specs turns the description of a process, written as Prolog facts,
// into a BPMN 2.0 diagram.
package pkg

import (
	"embed"
	"encoding/xml"
	"fmt"
	"maps"
	"slices"

	"github.com/Cl0v1s/specs/pkg/bpmn"
	"github.com/Cl0v1s/specs/pkg/lexer"
	"github.com/Cl0v1s/specs/pkg/parser"
	"github.com/ichiban/prolog"
	"github.com/ichiban/prolog/engine"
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

type Answers struct {
	Answers []Answer `xml:"Answer"`
}

type Answer map[string]prolog.TermString

func (a Answer) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	type binding struct {
		Name  string `xml:"name,attr"`
		Value string `xml:",chardata"`
	}
	var out struct {
		Vars []binding `xml:"var"`
	}
	for _, name := range slices.Sorted(maps.Keys(a)) {
		out.Vars = append(out.Vars, binding{name, string(a[name])})
	}
	return e.EncodeElement(out, start)
}

// Interpreter validates the facts and returns a Prolog interpreter loaded with
// them and with the BPMN vocabulary. The error lists every broken rule.
func Interpreter(fileContent string) (*prolog.Interpreter, error) {
	// check if prolog program is valid
	pr := prolog.New(nil, nil)
	sandbox(pr)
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

func Query(fileContent string, query string) (string, error) {
	pr, err := Interpreter(fileContent)
	if err != nil {
		return "", err
	}
	solutions, err := pr.Query(query)
	if err != nil {
		return "", err
	}
	defer solutions.Close()

	answers := make([]Answer, 0)
	for solutions.Next() {
		s := make(Answer)
		if err := solutions.Scan(&s); err != nil {
			return "", err
		}
		answers = append(answers, s)
	}

	if err := solutions.Err(); err != nil {
		return "", err
	}

	results, err := xml.Marshal(answers)
	if err != nil {
		return "", err
	}

	return string(results), nil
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

// sandbox replaces the predicates reaching the system: a process only describes.
func sandbox(pr *prolog.Interpreter) {
	// no file to consult nor to include
	pr.FS = embed.FS{}
	denied := func(env *engine.Env) *engine.Promise {
		return engine.Error(fmt.Errorf("io is forbidden in a process file"))
	}
	pr.Register4(engine.NewAtom("open"), func(_ *engine.VM, _, _, _, _ engine.Term, _ engine.Cont, env *engine.Env) *engine.Promise {
		return denied(env)
	})
	pr.Register1(engine.NewAtom("halt"), func(_ *engine.VM, _ engine.Term, _ engine.Cont, env *engine.Env) *engine.Promise {
		return denied(env)
	})
}
