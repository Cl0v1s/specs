package parser

import (
	"slices"
	"strings"

	lexer "github.com/Cl0v1s/specs/pkg/lexer"
	"github.com/bzick/tokenizer"
)

type lexeme struct {
	key    string
	value  string
	indent string
	line   int
	term   Term
}

func (l lexeme) isComment() bool {
	return l.key == getlexerCode(lexer.TComment) || l.key == getlexerCode(lexer.TMultilinesComment)
}

// read lists the tokens of a stream.
func read(stream *tokenizer.Stream) []lexeme {
	result := []lexeme{}
	for ; stream.IsValid(); stream.GoNext() {
		t := stream.CurrentToken()
		l := lexeme{key: getlexerCode(int(t.Key())), value: t.ValueString(), indent: string(t.Indent()), line: t.Line()}
		switch {
		case t.IsKeyword() || t.IsString() && t.StringKey() != lexer.TComment && t.StringKey() != lexer.TMultilinesComment:
			l.key = "K"
		case t.IsString():
			l.key = getlexerCode(int(t.StringKey()))
		case t.ValueString() == "/":
			l.key = getlexerCode(lexer.TSlash)
		case t.IsNumber():
			l.key = "K"
			// the dot of "18." ends the clause
			if number, ok := strings.CutSuffix(l.value, "."); ok {
				l.value = number
				result = append(result, l)
				l = lexeme{key: getlexerCode(lexer.TDot), value: ".", line: l.line}
			}
		}
		result = append(result, l)
	}
	return result
}

func IsComparison(label string) bool {
	return label == "is" || slices.Contains(lexer.Comparisons, label)
}

func foldComparisons(lexemes []lexeme) []lexeme {
	result := []lexeme{}
	body, start, depth := false, false, 0
	for i := 0; i < len(lexemes); i++ {
		l := lexemes[i]
		if start && !l.isComment() && l.value != `\+` {
			start = false
			if fact, length := comparison(lexemes[i:]); length > 0 {
				result = append(result, lexeme{key: "F", value: fact.String(), line: l.line, term: fact})
				i += length - 1
				continue
			}
		}
		switch l.value {
		case ":-":
			body, start = true, true
		case "(":
			depth++
		case ")":
			depth--
		case ",":
			start = body && depth == 0
		case ".":
			body = false
		}
		result = append(result, l)
	}
	return result
}

func comparison(lexemes []lexeme) (Fact, int) {
	goal, depth, length := []lexeme{}, 0, 0
scan:
	for ; length < len(lexemes); length++ {
		l := lexemes[length]
		switch {
		case l.isComment():
			continue
		case l.value == "(":
			depth++
		case l.value == ")":
			depth--
		case depth == 0 && (l.value == "," || l.value == "."):
			break scan
		}
		goal = append(goal, l)
	}
	for len(goal) > 2 && goal[0].value == "(" && closing(goal) == len(goal)-1 {
		goal = goal[1 : len(goal)-1]
	}
	operator := -1
	for i, l := range goal {
		switch {
		case l.value == "(":
			depth++
		case l.value == ")":
			depth--
		case depth == 0 && IsComparison(l.value):
			operator = i
		}
	}
	if operator <= 0 || operator == len(goal)-1 {
		return Fact{}, 0
	}
	side := func(lexemes []lexeme) Atom {
		text := ""
		for _, l := range lexemes {
			text += l.indent + l.value
		}
		return Atom{label: strings.Join(strings.Fields(text), " ")}
	}
	return Fact{
		Head: Atom{label: goal[operator].value},
		Tail: And{Body: []Atom{side(goal[:operator]), side(goal[operator+1:])}},
	}, length
}

func closing(lexemes []lexeme) int {
	depth := 0
	for i, l := range lexemes {
		switch l.value {
		case "(":
			depth++
		case ")":
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}
