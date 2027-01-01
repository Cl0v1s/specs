package pkg

import (
	"github.com/Cl0v1s/specs/pkg/dmn"
	"github.com/Cl0v1s/specs/pkg/lexer"
	"github.com/Cl0v1s/specs/pkg/parser"
)

// GenerateDMN validates the facts, then renders business rules, and what they
// require, as a DMN document, diagram included.
func GenerateDMN(fileContent string, rules ...string) (string, error) {
	interpreter, err := Interpreter(fileContent)
	if err != nil {
		return "", err
	}
	docs, err := documentation(interpreter)
	if err != nil {
		return "", err
	}
	stream := lexer.Init().ParseString(fileContent)
	defer stream.Close()
	program, err := parser.Parse(stream)
	if err != nil {
		return "", err
	}
	result, err := dmn.Generate(program, rules, docs)
	return string(result), err
}
