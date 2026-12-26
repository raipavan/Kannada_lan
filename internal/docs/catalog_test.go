package docs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/namma-kannada/namma/internal/compiler"
	"github.com/namma-kannada/namma/internal/token"
)

func TestCatalogMatchesTokensBuiltinsAndGrammar(t *testing.T) {
	// 1. Every keyword in token.AllKeywords() must exist in Catalog.
	for word := range token.AllKeywords() {
		entry, ok := ByWord(word)
		if !ok {
			t.Errorf("token keyword %q is missing from internal/docs.Catalog", word)
			continue
		}
		if entry.Kind != KindKeyword && entry.Kind != KindLiteral {
			t.Errorf("token keyword %q has unexpected catalog kind %q", word, entry.Kind)
		}
	}

	// 2. Every builtin in compiler.BuiltinSpecs must exist in Catalog as KindBuiltin.
	for _, spec := range compiler.BuiltinSpecs {
		for _, word := range []string{spec.Kanglish, spec.Kannada} {
			entry, ok := ByWord(word)
			if !ok {
				t.Errorf("compiler builtin %q is missing from internal/docs.Catalog", word)
				continue
			}
			if entry.Kind != KindBuiltin {
				t.Errorf("compiler builtin %q has catalog kind %q, want %q", word, entry.Kind, KindBuiltin)
			}
		}
	}

	// 3. Every catalog spelling must appear in the VS Code TextMate grammar.
	grammarPath := filepath.Join("..", "..", "extensions", "vscode-namma-kannada", "syntaxes", "namma.tmLanguage.json")
	raw, err := os.ReadFile(grammarPath)
	if err != nil {
		t.Fatalf("could not read TextMate grammar at %s: %v", grammarPath, err)
	}
	grammarText := string(raw)

	for _, entry := range Catalog {
		for _, sp := range entry.Spellings {
			if !strings.Contains(grammarText, sp.Kanglish) {
				t.Errorf("catalog Kanglish word %q missing from namma.tmLanguage.json", sp.Kanglish)
			}
			if !strings.Contains(grammarText, sp.Kannada) {
				t.Errorf("catalog Kannada word %q missing from namma.tmLanguage.json", sp.Kannada)
			}
		}
	}
}

func TestTranslateWordPreservesAliases(t *testing.T) {
	pairs := [][2]string{
		{"karya", "ಕಾರ್ಯ"},
		{"kelsa", "ಕೆಲಸ"},
		{"illadidre", "ಇಲ್ಲದಿದ್ದರೆ"},
		{"illandre", "ಇಲ್ಲಂದ್ರೆ"},
		{"aadre", "ಆದರೆ"},
		{"ondvele", "ಒಂದುವೇಳೆ"},
		{"nija", "ನಿಜ"},
		{"helu", "ಹೇಳು"},
	}
	for _, p := range pairs {
		if got, ok := TranslateWord(p[0], true); !ok || got != p[1] {
			t.Errorf("TranslateWord(%q, true) = (%q, %v), want (%q, true)", p[0], got, ok, p[1])
		}
		if got, ok := TranslateWord(p[1], false); !ok || got != p[0] {
			t.Errorf("TranslateWord(%q, false) = (%q, %v), want (%q, true)", p[1], got, ok, p[0])
		}
	}
}
