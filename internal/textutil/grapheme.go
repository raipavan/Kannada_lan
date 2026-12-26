package textutil

import (
	"strings"
	"unicode"
)

const (
	kannadaZero   = 0x0CE6 // ೦
	kannadaNine   = 0x0CEF // ೯
	kannadaVirama = 0x0CCD // ್
	zwj           = 0x200D
	zwnj          = 0x200C
)

// NormalizeKannadaNFC normalizes line endings and applies canonical Kannada
// Unicode vowel-sign compositions so input from different IMEs (Nudi, Baraha,
// Google Input Tools, OS keyboards) produces identical tokens.
func NormalizeKannadaNFC(s string) string {
	s = strings.TrimPrefix(s, "\uFEFF")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	// Order matters: longest sequences first.
	replacer := strings.NewReplacer(
		"\u0CC6\u0CC2\u0CD5", "\u0CCB", // ೆ + ೂ + ೕ -> ೋ
		"\u0CC6\u0CC2", "\u0CCA",       // ೆ + ೂ -> ೊ
		"\u0CCA\u0CD5", "\u0CCB",       // ೊ + ೕ -> ೋ
		"\u0CBF\u0CD5", "\u0CC0",       // ಿ + ೕ -> ೀ
		"\u0CC6\u0CD5", "\u0CC7",       // ೆ + ೕ -> ೇ
		"\u0CC6\u0CD6", "\u0CC8",       // ೆ + ೖ -> ೈ
	)
	return replacer.Replace(s)
}

// NormalizeKannadaDigits converts Kannada numerals (೦–೯) into ASCII digits (0–9).
func NormalizeKannadaDigits(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r >= kannadaZero && r <= kannadaNine {
			b.WriteByte(byte('0' + (r - kannadaZero)))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// IsDigitRune reports whether r is an ASCII digit (0–9) or Kannada digit (೦–೯).
func IsDigitRune(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= kannadaZero && r <= kannadaNine)
}

func isCombiningMark(r rune) bool {
	return unicode.Is(unicode.Mn, r) ||
		unicode.Is(unicode.Mc, r) ||
		unicode.Is(unicode.Me, r) ||
		r == zwj ||
		r == zwnj
}

func isKannadaConsonant(r rune) bool {
	return (r >= 0x0C95 && r <= 0x0CB9) || r == 0x0CDE
}

// SplitGraphemes splits text into visual grapheme clusters with Kannada
// akshara (conjunct/ottakshara + matra) awareness.
// For example: "ಕನ್ನಡ" -> ["ಕ", "ನ್ನ", "ಡ"], "ನಮಸ್ಕಾರ" -> ["ನ", "ಮ", "ಸ್ಕಾ", "ರ"].
func SplitGraphemes(s string) []string {
	runes := []rune(s)
	if len(runes) == 0 {
		return nil
	}

	var clusters []string
	i := 0
	for i < len(runes) {
		start := i
		prev := runes[i]
		i++

		for i < len(runes) {
			cur := runes[i]
			if isCombiningMark(cur) {
				prev = cur
				i++
				continue
			}
			// Kannada conjuncts: consonant after virama (್) or ZWJ belongs to the same akshara.
			if (prev == kannadaVirama || prev == zwj) && isKannadaConsonant(cur) {
				prev = cur
				i++
				continue
			}
			break
		}

		clusters = append(clusters, string(runes[start:i]))
	}
	return clusters
}

// CountGraphemes returns the number of visual Kannada aksharas / graphemes in s.
func CountGraphemes(s string) int {
	return len(SplitGraphemes(s))
}
