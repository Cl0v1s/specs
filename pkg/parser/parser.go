package parser

import (
	"fmt"
	"strconv"
	"strings"

	lexer "github.com/Cl0v1s/specs/pkg/lexer"
	"github.com/bzick/tokenizer"
)

// parseError is what the parse functions panic with, Parse returns it.
type parseError string

func (e parseError) Error() string {
	return string(e)
}

type Token struct {
	key   string
	value string
	term  Term
}

type Term interface {
	String() string
}

type And struct {
	Body []Atom
}

func (a And) String() string {
	result := ""
	for i := 0; i < len(a.Body); i++ {
		if i > 0 {
			result += ","
		}
		result += a.Body[i].String()
	}
	return result
}

type Comment struct {
	content string
}

func (c Comment) String() string {
	return "/* " + c.content + " */"
}

type Atom struct {
	label string
}

func (atom Atom) String() string {
	return atom.label
}

func (atom Atom) Label() string {
	return atom.label
}

type Fact struct {
	Head Atom
	Tail And
}

func (fact Fact) String() string {
	return fact.Head.String() + "(" + fact.Tail.String() + ")"
}

type Not struct {
	fact Fact
}

func (not Not) String() string {
	return "\\+ " + not.fact.String()
}

type Rule struct {
	head Fact
	tail Program
}

func (rule Rule) String() string {
	result := rule.head.String() + ":-"
	for i := 0; i < len(rule.tail.Terms); i++ {
		if i > 0 {
			result += ","
		}
		result += rule.tail.Terms[i].String()
	}
	return result
}

type Directive struct {
	name Atom
	body And
}

func (directive Directive) String() string {
	return ":- " + directive.name.String() + " " + directive.body.String()
}

type Program struct {
	Terms []Term
}

func (program Program) String() string {
	t := ""
	for i := 0; i < len(program.Terms); i++ {
		_, ok := program.Terms[i].(Comment)
		if ok {
			t += program.Terms[i].String() + "\n"
			continue
		}
		t += program.Terms[i].String() + ".\n"
	}
	return t
}

func code(tokens []Token) string {
	results := ""
	for i := 0; i < len(tokens); i++ {
		t := tokens[i]
		results += t.key
	}
	return results
}

func parseAtom(stack []Token) Atom {
	label := ""
	for i := 0; i < len(stack); i++ {
		label += stack[i].value
	}
	return Atom{label: label}
}

func parseAnd(stack []Token) And {
	body := make([]Atom, 0)
	for i := 0; i < len(stack); i++ {
		atom, ok := stack[i].term.(Atom)
		if ok {
			body = append(body, atom)
		}

		and, ok := stack[i].term.(And)
		if ok {
			body = append(body, and.Body...)
		}
	}
	return And{Body: body}
}

func parseComment(stack []Token) Comment {
	return Comment{content: strings.TrimSpace(strings.TrimPrefix(stack[0].value, "%"))}
}

func parseMultilinesComment(stack []Token) Comment {
	content, ok := strings.CutSuffix(strings.TrimPrefix(stack[0].value, "/*"), "*/")
	if !ok {
		panic(parseError("Comment must end with */"))
	}
	return Comment{content: strings.TrimSpace(content)}
}

func parseArity(stack []Token) Token {
	arity := "/" + stack[2].value

	atom, ok := stack[0].term.(Atom)
	if ok {
		a := Atom{label: atom.label + arity}
		return Token{key: "A", value: a.label, term: a}
	}

	and, ok := stack[0].term.(And)
	if !ok {
		panic(parseError("Arity must follow Atom or And"))
	}

	// a, b/1 is already reduced to &/1, the arity belongs to the last atom
	last := len(and.Body) - 1
	and.Body[last] = Atom{label: and.Body[last].label + arity}
	return Token{key: "&", value: and.String(), term: and}
}

func parseNot(stack []Token) Not {
	fact, ok := stack[1].term.(Fact)
	if !ok {
		panic(parseError("Not must be followed by Fact"))
	}
	return Not{fact: fact}
}

func parseFact(stack []Token) Fact {
	head, ok := stack[0].term.(Atom)
	if !ok {
		panic(parseError("Fact head must be Atom"))
	}

	_, okAtom := stack[2].term.(Atom)
	if okAtom {
		a := parseAnd([]Token{stack[2]})
		stack[2].term = a
	}

	and, okAnd := stack[2].term.(And)
	if !okAnd {
		panic(parseError("Fact tail must be And"))
	}

	return Fact{
		Head: head,
		Tail: and,
	}

}

func parseTail(stack []Token) Program {
	terms := make([]Term, 0)
	for i := 0; i < len(stack); i++ {
		fact, ok := stack[i].term.(Fact)
		if ok {
			terms = append(terms, fact)
		}

		not, ok := stack[i].term.(Not)
		if ok {
			terms = append(terms, not)
		}

		tail, ok := stack[i].term.(Program)
		if ok {
			terms = append(terms, tail.Terms...)
		}
	}
	return Program{Terms: terms}
}

func parseRule(stack []Token) Rule {
	head, ok := stack[0].term.(Fact)
	if !ok {
		panic(parseError("Rule head must be Fact"))
	}

	tail, ok := stack[1].term.(Program)
	if !ok {
		panic(parseError("Rule tail must be Program"))
	}

	return Rule{
		head: head,
		tail: tail,
	}
}

func parseDirective(stack []Token) Directive {
	name, ok := stack[1].term.(Atom)
	if !ok {
		panic(parseError("Directive name must be Atom"))
	}

	return Directive{
		name: name,
		body: parseAnd([]Token{stack[2]}),
	}
}

func getlexerCode(v int) string {
	r := strconv.FormatInt(int64(v), 10)
	return r
}

func match(stack []Token, terms []Term) ([]Token, []Term) {
	pattern := code(stack)
	for l := len(pattern) - 1; l >= 0; l-- {
		subpattern := pattern[l:]
		switch subpattern {
		case "K":
			a := parseAtom(stack[l:])
			stack = append(stack[:l], Token{key: "A", value: a.label, term: a})
			pattern = code(stack)
			l = len(pattern) - 1
		// % a \n
		case getlexerCode(lexer.TComment):
			c := parseComment(stack[l:])
			terms = append(terms, c)
			stack = stack[:l]
			pattern = code(stack)
			l = len(pattern) - 1
		// /* ... */
		case getlexerCode(lexer.TMultilinesComment):
			c := parseMultilinesComment(stack[l:])
			terms = append(terms, c)
			stack = stack[:l]
			pattern = code(stack)
			l = len(pattern) - 1
		// a/1 and &/1
		case "A" + getlexerCode(lexer.TSlash) + "A", "&" + getlexerCode(lexer.TSlash) + "A":
			t := parseArity(stack[l:])
			stack = append(stack[:l], t)
			pattern = code(stack)
			l = len(pattern) - 1
		// a,b and &,a
		case "A" + getlexerCode(lexer.TComma) + "A", "&" + getlexerCode(lexer.TComma) + "A", "&" + getlexerCode(lexer.TComma) + "&":
			a := parseAnd(stack[l:])
			stack = append(stack[:l], Token{key: "&", value: a.String(), term: a})
			pattern = code(stack)
			l = len(pattern) - 1
		// a(b) and a(b, c)
		case "A" + getlexerCode(lexer.TParenthesis) + "A" + getlexerCode(lexer.TParenthesis), "A" + getlexerCode(lexer.TParenthesis) + "&" + getlexerCode(lexer.TParenthesis):
			a := parseFact(stack[l:])
			stack = append(stack[:l], Token{key: "F", value: a.String(), term: a})
			pattern = code(stack)
			l = len(pattern) - 1
		// \+ a(b)
		case getlexerCode(lexer.TNot) + "F":
			n := parseNot(stack[l:])
			stack = append(stack[:l], Token{key: "N", value: n.String(), term: n})
			pattern = code(stack)
			l = len(pattern) - 1
		// :- a(b) and :- a(b), \+ c(d)
		case getlexerCode(lexer.TImplies) + "F", getlexerCode(lexer.TImplies) + "N", "T" + getlexerCode(lexer.TComma) + "F", "T" + getlexerCode(lexer.TComma) + "N":
			p := parseTail(stack[l:])
			stack = append(stack[:l], Token{key: "T", value: p.String(), term: p})
			pattern = code(stack)
			l = len(pattern) - 1
		// a(b) :- c(d).
		case "FT" + getlexerCode(lexer.TDot):
			r := parseRule(stack[l:])
			terms = append(terms, r)
			stack = stack[:l]
			pattern = code(stack)
			l = len(pattern) - 1
		// :- a b/1. and :- a b/1, c/2.
		case getlexerCode(lexer.TImplies) + "AA" + getlexerCode(lexer.TDot), getlexerCode(lexer.TImplies) + "A&" + getlexerCode(lexer.TDot):
			d := parseDirective(stack[l:])
			terms = append(terms, d)
			stack = stack[:l]
			pattern = code(stack)
			l = len(pattern) - 1
		// a(b).
		case "F" + getlexerCode(lexer.TDot):
			terms = append(terms, stack[l].term)
			stack = stack[:l]
			pattern = code(stack)
			l = len(pattern) - 1
		}

	}
	return stack, terms
}

// Parse builds the terms of a Prolog text. It returns an error when the text
// uses a syntax that is not supported.
func Parse(stream *tokenizer.Stream) (program Program, err error) {
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(parseError)
			if !ok {
				panic(r)
			}
			program, err = Program{}, e
		}
	}()

	stack := make([]Token, 0)
	terms := make([]Term, 0)
	for stream.IsValid() {
		t := stream.CurrentToken()
		k := getlexerCode(int(t.Key()))
		if t.IsKeyword() {
			k = "K"
		} else if t.StringKey() == lexer.TComment {
			k = getlexerCode(lexer.TComment)
		} else if t.StringKey() == lexer.TMultilinesComment {
			k = getlexerCode(lexer.TMultilinesComment)
		} else if t.ValueString() == "/" {
			k = getlexerCode(lexer.TSlash)
		} else if t.IsString() {
			k = "K"
		} else if t.IsNumber() {
			k = "K"
		}
		// match relies on keys of a single character
		if len(k) != 1 {
			return Program{}, fmt.Errorf("line %d: unexpected %q", t.Line(), t.ValueString())
		}
		stack = append(stack, Token{key: k, value: t.ValueString()})
		stack, terms = match(stack, terms)
		stream.GoNext()
	}

	if len(stack) > 0 {
		values := make([]string, 0, len(stack))
		for _, t := range stack {
			values = append(values, t.value)
		}
		return Program{}, fmt.Errorf("unexpected end of file, not understood: %s", strings.Join(values, " "))
	}

	return Program{Terms: terms}, nil
}

// Args returns the arguments of a fact, as written.
func (fact Fact) Args() []string {
	args := make([]string, 0, len(fact.Tail.Body))
	for _, atom := range fact.Tail.Body {
		args = append(args, atom.label)
	}
	return args
}

// Fact returns what is negated.
func (not Not) Fact() Fact {
	return not.fact
}

// Head returns the conclusion of a rule.
func (rule Rule) Head() Fact {
	return rule.head
}

// Body returns the goals of a rule, each one a Fact or a Not.
func (rule Rule) Body() []Term {
	return rule.tail.Terms
}
