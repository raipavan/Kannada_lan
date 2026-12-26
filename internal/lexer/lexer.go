package lexer

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/namma-kannada/namma/internal/diag"
	"github.com/namma-kannada/namma/internal/textutil"
	"github.com/namma-kannada/namma/internal/token"
)

func isIdentStart(r rune) bool {
	return unicode.IsLetter(r) || r == '_'
}

func isIdentCont(r rune) bool {
	return unicode.IsLetter(r) ||
		unicode.IsMark(r) ||
		unicode.IsDigit(r) ||
		r == '_' ||
		r == '\u200C' ||
		r == '\u200D'
}

func Tokenize(rawSource string) ([]token.Token, *diag.NammaError) {
	source := textutil.NormalizeKannadaNFC(rawSource)
	lines := strings.Split(source, "\n")

	var tokens []token.Token
	indentStack := []int{0}
	bracketDepth := 0
	lineStartOffset := 0

	for lineIdx, lineText := range lines {
		lineNum := lineIdx + 1
		runes := []rune(lineText)
		curLineStart := lineStartOffset
		lineStartOffset += len(runes) + 1

		pos := 0
		indent := 0
		for pos < len(runes) {
			r := runes[pos]
			if r == ' ' {
				indent++
				pos++
			} else if r == '\t' {
				return nil, diag.New(
					diag.LexError,
					"ಇಂಡೆಂಟೇಶನ್‌ಗೆ ಟ್ಯಾಬ್ (\\t) ಬದಲಿಗೆ ಸ್ಪೇಸ್ (4 ಸ್ಪೇಸ್) ಬಳಸಿ.",
					"Use spaces (4 spaces recommended) instead of tabs for indentation.",
					lineNum,
					pos+1,
					source,
				)
			} else {
				break
			}
		}

		// Skip blank and comment-only lines.
		if pos >= len(runes) || runes[pos] == '#' {
			continue
		}

		if bracketDepth == 0 {
			curIndent := indentStack[len(indentStack)-1]
			if indent > curIndent {
				indentStack = append(indentStack, indent)
				tokens = append(tokens, token.Token{
					Type: token.INDENT,
					Line: lineNum,
					Col:  indent + 1,
				})
			} else if indent < curIndent {
				for len(indentStack) > 1 && indentStack[len(indentStack)-1] > indent {
					indentStack = indentStack[:len(indentStack)-1]
					tokens = append(tokens, token.Token{
						Type: token.DEDENT,
						Line: lineNum,
						Col:  indent + 1,
					})
				}
				if indentStack[len(indentStack)-1] != indent {
					return nil, diag.New(
						diag.LexError,
						fmt.Sprintf("ತಪ್ಪಾದ ಇಂಡೆಂಟೇಶನ್ ಮಟ್ಟ (%d ಸ್ಪೇಸ್). ಹಿಂದಿನ ಬ್ಲಾಕ್ ಜೊತೆ ಹೊಂದಿಕೆಯಾಗುತ್ತಿಲ್ಲ.", indent),
						fmt.Sprintf("Inconsistent indentation level (%d spaces). Does not match any outer block.", indent),
						lineNum,
						indent+1,
						source,
					)
				}
			}
		}

		colAt := func(runeIdx int) int {
			return textutil.CountGraphemes(string(runes[:runeIdx])) + 1
		}

		for pos < len(runes) {
			r := runes[pos]
			if r == ' ' || r == '\t' {
				pos++
				continue
			}
			if r == '#' {
				break
			}

			startCol := colAt(pos)

			// Strings
			if r == '"' || r == '\'' {
				startPos := pos
				quote := r
				pos++
				var sb strings.Builder
				closed := false
				for pos < len(runes) {
					c := runes[pos]
					if c == '\\' {
						pos++
						if pos >= len(runes) {
							return nil, diag.New(
								diag.LexError,
								"ಪದದ ಕೊನೆಯಲ್ಲಿ ಅಪೂರ್ಣ ಎಸ್ಕೇಪ್ ಅಕ್ಷರ (\\) ಇದೆ.",
								"Incomplete escape sequence at end of line.",
								lineNum,
								colAt(pos),
								source,
							)
						}
						switch runes[pos] {
						case 'n':
							sb.WriteByte('\n')
						case 't':
							sb.WriteByte('\t')
						case '\\':
							sb.WriteByte('\\')
						case '"':
							sb.WriteByte('"')
						case '\'':
							sb.WriteByte('\'')
						default:
							sb.WriteRune(runes[pos])
						}
						pos++
						continue
					}
					if c == quote {
						closed = true
						pos++
						break
					}
					sb.WriteRune(c)
					pos++
				}
				if !closed {
					return nil, diag.New(
						diag.LexError,
						fmt.Sprintf("ಮುಚ್ಚದ ಪದ (String): %c ಚಿಹ್ನೆ ಕಾಣೆಯಾಗಿದೆ.", quote),
						fmt.Sprintf("Unterminated string literal: missing closing %c.", quote),
						lineNum,
						startCol,
						source,
					)
				}
				tokens = append(tokens, token.Token{
					Type:      token.STRING,
					Lexeme:    sb.String(),
					Line:      lineNum,
					Col:       startCol,
					RuneStart: curLineStart + startPos,
					RuneEnd:   curLineStart + pos,
				})
				continue
			}

			// Numbers (ASCII 0-9 and Kannada ೦-೯)
			if textutil.IsDigitRune(r) {
				startPos := pos
				for pos < len(runes) && textutil.IsDigitRune(runes[pos]) {
					pos++
				}
				if pos+1 < len(runes) && runes[pos] == '.' && textutil.IsDigitRune(runes[pos+1]) {
					pos++
					for pos < len(runes) && textutil.IsDigitRune(runes[pos]) {
						pos++
					}
				}
				rawNum := string(runes[startPos:pos])
				normNum := textutil.NormalizeKannadaDigits(rawNum)
				val, err := strconv.ParseFloat(normNum, 64)
				if err != nil {
					return nil, diag.New(
						diag.LexError,
						fmt.Sprintf("ಅಮಾನ್ಯ ಸಂಖ್ಯೆ '%s'.", rawNum),
						fmt.Sprintf("Invalid number literal '%s'.", rawNum),
						lineNum,
						startCol,
						source,
					)
				}
				tokens = append(tokens, token.Token{
					Type:      token.NUMBER,
					Lexeme:    rawNum,
					NumVal:    val,
					Line:      lineNum,
					Col:       startCol,
					RuneStart: curLineStart + startPos,
					RuneEnd:   curLineStart + pos,
				})
				continue
			}

			// Identifiers & dual-script keywords
			if isIdentStart(r) {
				startPos := pos
				pos++
				for pos < len(runes) && isIdentCont(runes[pos]) {
					pos++
				}
				word := textutil.NormalizeKannadaNFC(string(runes[startPos:pos]))
				if tt, ok := token.LookupKeyword(word); ok {
					tokens = append(tokens, token.Token{
						Type:      tt,
						Lexeme:    word,
						Line:      lineNum,
						Col:       startCol,
						RuneStart: curLineStart + startPos,
						RuneEnd:   curLineStart + pos,
					})
				} else {
					tokens = append(tokens, token.Token{
						Type:      token.IDENTIFIER,
						Lexeme:    word,
						Line:      lineNum,
						Col:       startCol,
						RuneStart: curLineStart + startPos,
						RuneEnd:   curLineStart + pos,
					})
				}
				continue
			}

			// Two-character operators
			var next rune
			if pos+1 < len(runes) {
				next = runes[pos+1]
			}
			if r == '=' && next == '=' {
				tokens = append(tokens, token.Token{Type: token.EQUAL_EQUAL, Lexeme: "==", Line: lineNum, Col: startCol, RuneStart: curLineStart + pos, RuneEnd: curLineStart + pos + 2})
				pos += 2
				continue
			}
			if r == '!' && next == '=' {
				tokens = append(tokens, token.Token{Type: token.BANG_EQUAL, Lexeme: "!=", Line: lineNum, Col: startCol, RuneStart: curLineStart + pos, RuneEnd: curLineStart + pos + 2})
				pos += 2
				continue
			}
			if r == '<' && next == '=' {
				tokens = append(tokens, token.Token{Type: token.LESS_EQUAL, Lexeme: "<=", Line: lineNum, Col: startCol, RuneStart: curLineStart + pos, RuneEnd: curLineStart + pos + 2})
				pos += 2
				continue
			}
			if r == '>' && next == '=' {
				tokens = append(tokens, token.Token{Type: token.GREATER_EQUAL, Lexeme: ">=", Line: lineNum, Col: startCol, RuneStart: curLineStart + pos, RuneEnd: curLineStart + pos + 2})
				pos += 2
				continue
			}
			if r == '+' && next == '=' {
				tokens = append(tokens, token.Token{Type: token.PLUS_EQUAL, Lexeme: "+=", Line: lineNum, Col: startCol, RuneStart: curLineStart + pos, RuneEnd: curLineStart + pos + 2})
				pos += 2
				continue
			}
			if r == '-' && next == '=' {
				tokens = append(tokens, token.Token{Type: token.MINUS_EQUAL, Lexeme: "-=", Line: lineNum, Col: startCol, RuneStart: curLineStart + pos, RuneEnd: curLineStart + pos + 2})
				pos += 2
				continue
			}

			// Single-character operators and delimiters
			var single token.TokenType
			switch r {
			case '+':
				single = token.PLUS
			case '-':
				single = token.MINUS
			case '*':
				single = token.STAR
			case '/':
				single = token.SLASH
			case '%':
				single = token.PERCENT
			case '=':
				single = token.EQUAL
			case '<':
				single = token.LESS
			case '>':
				single = token.GREATER
			case '(':
				single = token.LPAREN
				bracketDepth++
			case ')':
				single = token.RPAREN
				if bracketDepth > 0 {
					bracketDepth--
				}
			case '[':
				single = token.LBRACKET
				bracketDepth++
			case ']':
				single = token.RBRACKET
				if bracketDepth > 0 {
					bracketDepth--
				}
			case '{':
				single = token.LBRACE
				bracketDepth++
			case '}':
				single = token.RBRACE
				if bracketDepth > 0 {
					bracketDepth--
				}
			case ',':
				single = token.COMMA
			case ':':
				single = token.COLON
			default:
				return nil, diag.New(
					diag.LexError,
					fmt.Sprintf("ಅಪರಿಚಿತ ಚಿಹ್ನೆ '%c' ಸಿಕ್ಕಿದೆ.", r),
					fmt.Sprintf("Unexpected character '%c'.", r),
					lineNum,
					startCol,
					source,
				)
			}
			tokens = append(tokens, token.Token{
				Type:      single,
				Lexeme:    string(r),
				Line:      lineNum,
				Col:       startCol,
				RuneStart: curLineStart + pos,
				RuneEnd:   curLineStart + pos + 1,
			})
			pos++
		}

		if bracketDepth == 0 {
			tokens = append(tokens, token.Token{
				Type:   token.NEWLINE,
				Lexeme: "\n",
				Line:   lineNum,
				Col:    colAt(len(runes)),
			})
		}
	}

	endLine := len(lines)
	if len(tokens) > 0 && tokens[len(tokens)-1].Type != token.NEWLINE {
		tokens = append(tokens, token.Token{Type: token.NEWLINE, Lexeme: "\n", Line: endLine, Col: 1})
	}
	for len(indentStack) > 1 {
		indentStack = indentStack[:len(indentStack)-1]
		tokens = append(tokens, token.Token{Type: token.DEDENT, Line: endLine, Col: 1})
	}
	tokens = append(tokens, token.Token{Type: token.EOF, Line: endLine, Col: 1})
	return tokens, nil
}
