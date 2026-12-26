package token

import "github.com/namma-kannada/namma/internal/textutil"

type TokenType string

const (
	// Literals
	NUMBER     TokenType = "NUMBER"
	STRING     TokenType = "STRING"
	IDENTIFIER TokenType = "IDENTIFIER"

	// Structure
	NEWLINE TokenType = "NEWLINE"
	INDENT  TokenType = "INDENT"
	DEDENT  TokenType = "DEDENT"
	EOF     TokenType = "EOF"

	// Keywords
	IDU            TokenType = "IDU"
	ONDVELE        TokenType = "ONDVELE"
	ATHAVA_ONDVELE TokenType = "ATHAVA_ONDVELE"
	ILLANDRE       TokenType = "ILLANDRE"
	IRUVAVAREGU    TokenType = "IRUVAVAREGU"
	PRATI          TokenType = "PRATI"
	OLAGE          TokenType = "OLAGE"
	KELSA          TokenType = "KELSA"
	VAPAS          TokenType = "VAPAS"
	NILLISU        TokenType = "NILLISU"
	MUNDUVARI      TokenType = "MUNDUVARI"
	SARI           TokenType = "SARI"
	TAPPU          TokenType = "TAPPU"
	KHALI          TokenType = "KHALI"
	MATTU          TokenType = "MATTU"
	ATHAVA         TokenType = "ATHAVA"
	ALLA           TokenType = "ALLA"

	// Operators
	PLUS          TokenType = "PLUS"
	MINUS         TokenType = "MINUS"
	STAR          TokenType = "STAR"
	SLASH         TokenType = "SLASH"
	PERCENT       TokenType = "PERCENT"
	EQUAL         TokenType = "EQUAL"
	EQUAL_EQUAL   TokenType = "EQUAL_EQUAL"
	BANG_EQUAL    TokenType = "BANG_EQUAL"
	LESS          TokenType = "LESS"
	LESS_EQUAL    TokenType = "LESS_EQUAL"
	GREATER       TokenType = "GREATER"
	GREATER_EQUAL TokenType = "GREATER_EQUAL"
	PLUS_EQUAL    TokenType = "PLUS_EQUAL"
	MINUS_EQUAL   TokenType = "MINUS_EQUAL"

	// Delimiters
	LPAREN   TokenType = "LPAREN"
	RPAREN   TokenType = "RPAREN"
	LBRACKET TokenType = "LBRACKET"
	RBRACKET TokenType = "RBRACKET"
	LBRACE   TokenType = "LBRACE"
	RBRACE   TokenType = "RBRACE"
	COMMA    TokenType = "COMMA"
	COLON    TokenType = "COLON"
)

type Token struct {
	Type      TokenType
	Lexeme    string
	NumVal    float64
	Line      int
	Col       int
	RuneStart int
	RuneEnd   int
}

var keywords = map[string]TokenType{
	// Variable declaration (optional)
	"idu": IDU,
	"ಇದು": IDU,

	// Conditionals
	"ondvele":  ONDVELE,
	"aadre":    ONDVELE,
	"ಒಂದುವೇಳೆ": ONDVELE,
	"ಆದರೆ":     ONDVELE,

	"athava_ondvele": ATHAVA_ONDVELE,
	"ಅಥವಾ_ಒಂದುವೇಳೆ":  ATHAVA_ONDVELE,

	"illandre":  ILLANDRE,
	"illadidre": ILLANDRE,
	"ಇಲ್ಲಂದ್ರೆ":  ILLANDRE,
	"ಇಲ್ಲದಿದ್ದರೆ": ILLANDRE,

	// Loops
	"iruvavaregu": IRUVAVAREGU,
	"ಇರುವವರೆಗೆ":   IRUVAVAREGU,

	"prati": PRATI,
	"ಪ್ರತಿ": PRATI,

	"olage": OLAGE,
	"ಒಳಗೆ": OLAGE,

	// Functions
	"kelsa": KELSA,
	"karya": KELSA,
	"ಕೆಲಸ":  KELSA,
	"ಕಾರ್ಯ": KELSA,

	"vapas": VAPAS,
	"ವಾಪಸ್": VAPAS,

	// Loop control
	"nillisu": NILLISU,
	"ನಿಲ್ಲಿಸು": NILLISU,

	"munduvari": MUNDUVARI,
	"ಮುಂದುವರಿ":  MUNDUVARI,

	// Literals
	"sari": SARI,
	"nija": SARI,
	"ಸರಿ":  SARI,
	"ನಿಜ":  SARI,

	"tappu": TAPPU,
	"sullu": TAPPU,
	"ತಪ್ಪು": TAPPU,
	"ಸುಳ್ಳು": TAPPU,

	"khali": KHALI,
	"ಖಾಲಿ":  KHALI,

	// Logical ops
	"mattu": MATTU,
	"ಮತ್ತು": MATTU,

	"athava": ATHAVA,
	"ಅಥವಾ":   ATHAVA,

	"alla": ALLA,
	"ಅಲ್ಲ": ALLA,
}

func LookupKeyword(word string) (TokenType, bool) {
	tt, ok := keywords[textutil.NormalizeKannadaNFC(word)]
	return tt, ok
}

// AllKeywords returns a shallow copy of every registered keyword spelling.
func AllKeywords() map[string]TokenType {
	out := make(map[string]TokenType, len(keywords))
	for k, v := range keywords {
		out[k] = v
	}
	return out
}
