package lexer

import "github.com/bzick/tokenizer"

const (
	TComma = iota + 1
	TImplies
	TDot
	TParenthesis
	TMultilinesComment
	TComment
	TWhitespace
	TSlash
	TNot
	TCompare
)

var Comparisons = []string{"=:=", `=\=`, `\==`, `\=`, "==", ">=", "=<", ">", "<", "="}

func Init() *tokenizer.Tokenizer {
	lexer := tokenizer.New()
	lexer.DefineTokens(TComma, []string{","})
	lexer.DefineTokens(TDot, []string{"."})
	lexer.DefineTokens(TImplies, []string{":-"})
	lexer.DefineTokens(TParenthesis, []string{"(", ")"})
	lexer.DefineTokens(TNot, []string{`\+`})
	lexer.DefineTokens(TCompare, Comparisons)
	lexer.DefineStringToken(TComment, "%", "\n")
	// "/" (TSlash) is not defined here, it would be read before "/*"
	lexer.DefineStringToken(TMultilinesComment, "/*", "*/")
	lexer.DefineStringToken(tokenizer.TokenKeyword, `"`, `"`).SetEscapeSymbol(tokenizer.BackSlash)
	lexer.DefineStringToken(tokenizer.TokenKeyword, `'`, `'`).SetEscapeSymbol(tokenizer.BackSlash)
	lexer.AllowKeywordSymbols(tokenizer.Underscore, tokenizer.Numbers)

	return lexer
}
