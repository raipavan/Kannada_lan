package convert

import (
	"strings"

	"github.com/namma-kannada/namma/internal/diag"
	"github.com/namma-kannada/namma/internal/docs"
	"github.com/namma-kannada/namma/internal/lexer"
	"github.com/namma-kannada/namma/internal/textutil"
	"github.com/namma-kannada/namma/internal/token"
)

type Target string

const (
	TargetKannada  Target = "kn"
	TargetKanglish Target = "kanglish"
)

type DigitMode string

const (
	DigitsKeep    DigitMode = "keep"
	DigitsKannada DigitMode = "kn"
	DigitsASCII   DigitMode = "ascii"
)

const kannadaZero = 0x0CE6 // ೦

func toKannadaDigits(s string) string {
	var b strings.Builder
	b.Grow(len(s) * 2)
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(rune(kannadaZero + (r - '0')))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Convert converts keywords, literals, and built-in function names between
// Kannada Unicode and Romanized Kanglish while preserving comments, strings,
// whitespace, indentation, and user identifiers verbatim.
// Note: a user variable named identically to a built-in (e.g. "pada") is
// also converted because conversion operates on tokens without scope analysis.
func Convert(rawSource string, to Target, digits DigitMode) (string, *diag.NammaError) {
	source := textutil.NormalizeKannadaNFC(rawSource)
	tokens, err := lexer.Tokenize(source)
	if err != nil {
		return "", err
	}

	runes := []rune(source)
	toKannada := to == TargetKannada

	var out strings.Builder
	out.Grow(len(source))

	cursor := 0
	for _, tok := range tokens {
		switch tok.Type {
		case token.NEWLINE, token.INDENT, token.DEDENT, token.EOF:
			continue
		}
		if tok.RuneEnd <= tok.RuneStart || tok.RuneStart < cursor || tok.RuneEnd > len(runes) {
			continue
		}

		// Copy untouched whitespace, comments, and punctuation verbatim.
		out.WriteString(string(runes[cursor:tok.RuneStart]))
		orig := string(runes[tok.RuneStart:tok.RuneEnd])

		switch tok.Type {
		case token.NUMBER:
			switch digits {
			case DigitsASCII:
				out.WriteString(textutil.NormalizeKannadaDigits(orig))
			case DigitsKannada:
				out.WriteString(toKannadaDigits(orig))
			default:
				out.WriteString(orig)
			}
		case token.STRING:
			out.WriteString(orig)
		default:
			if repl, ok := docs.TranslateWord(tok.Lexeme, toKannada); ok {
				out.WriteString(repl)
			} else {
				out.WriteString(orig)
			}
		}

		cursor = tok.RuneEnd
	}

	// Copy any trailing whitespace, comments, or newlines after the last token.
	out.WriteString(string(runes[cursor:]))
	return out.String(), nil
}
