package diag

import (
	"fmt"
	"strings"

	"github.com/namma-kannada/namma/internal/textutil"
)

type ErrorLang string

const (
	LangBoth ErrorLang = "both"
	LangKN   ErrorLang = "kn"
	LangEN   ErrorLang = "en"
)

type ErrorKind string

const (
	LexError     ErrorKind = "LexError"
	ParseError   ErrorKind = "ParseError"
	CompileError ErrorKind = "CompileError"
	RuntimeError ErrorKind = "RuntimeError"
)

type NammaError struct {
	Kind      ErrorKind
	KnMessage string
	EnMessage string
	Line      int
	Col       int
	Source    string
}

func (e *NammaError) Error() string {
	return FormatError(e, LangBoth)
}

func New(kind ErrorKind, knMsg, enMsg string, line, col int, source string) *NammaError {
	if line < 1 {
		line = 1
	}
	if col < 1 {
		col = 1
	}
	return &NammaError{
		Kind:      kind,
		KnMessage: knMsg,
		EnMessage: enMsg,
		Line:      line,
		Col:       col,
		Source:    source,
	}
}

func knKindLabel(kind ErrorKind) string {
	switch kind {
	case LexError:
		return "ಅಕ್ಷರ ದೋಷ"
	case ParseError:
		return "ವಾಕ್ಯರಚನೆ ದೋಷ"
	case CompileError:
		return "ಸಂಕಲನ ದೋಷ"
	default:
		return "ಚಾಲನೆ ದೋಷ"
	}
}

func ParseErrorLang(raw string) ErrorLang {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "kn", "kannada":
		return LangKN
	case "en", "english":
		return LangEN
	default:
		return LangBoth
	}
}

func FormatError(err *NammaError, lang ErrorLang) string {
	var lines []string
	knKind := knKindLabel(err.Kind)

	switch lang {
	case LangKN:
		lines = append(lines, fmt.Sprintf("%s (ಸಾಲು %d, ಕಾಲಂ %d): %s", knKind, err.Line, err.Col, err.KnMessage))
	case LangEN:
		lines = append(lines, fmt.Sprintf("%s (Line %d, Col %d): %s", err.Kind, err.Line, err.Col, err.EnMessage))
	default:
		lines = append(lines, fmt.Sprintf("%s [ಸಾಲು %d, ಕಾಲಂ %d]: %s", knKind, err.Line, err.Col, err.KnMessage))
		lines = append(lines, fmt.Sprintf("%s [Line %d, Col %d]: %s", err.Kind, err.Line, err.Col, err.EnMessage))
	}

	normalized := textutil.NormalizeKannadaNFC(err.Source)
	srcLines := strings.Split(normalized, "\n")
	if err.Line >= 1 && err.Line <= len(srcLines) {
		srcLine := srcLines[err.Line-1]
		lineNum := fmt.Sprintf("%d", err.Line)
		lines = append(lines, fmt.Sprintf("%s | %s", lineNum, srcLine))
		pad := strings.Repeat(" ", len(lineNum))
		caretPad := strings.Repeat(" ", max(0, err.Col-1))
		lines = append(lines, fmt.Sprintf("%s | %s^", pad, caretPad))
	}

	return strings.Join(lines, "\n")
}
