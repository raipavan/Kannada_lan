package textutil

import "testing"

func TestCountGraphemesKannada(t *testing.T) {
	cases := []struct {
		input string
		want  int
	}{
		{"", 0},
		{"hello", 5},
		{"ಕನ್ನಡ", 3},     // ಕ, ನ್ನ, ಡ
		{"ನಮಸ್ಕಾರ", 4},   // ನ, ಮ, ಸ್ಕಾ, ರ
		{"ವಿದ್ಯಾರ್ಥಿ", 3}, // ವಿ, ದ್ಯಾ, ರ್ಥಿ
		{"ಸಂಖ್ಯೆ", 2},     // ಸಂ, ಖ್ಯೆ
	}
	for _, tc := range cases {
		got := CountGraphemes(tc.input)
		if got != tc.want {
			t.Errorf("CountGraphemes(%q) = %d, want %d (clusters: %v)", tc.input, got, tc.want, SplitGraphemes(tc.input))
		}
	}
}

func TestNormalizeKannadaDigits(t *testing.T) {
	if got := NormalizeKannadaDigits("೧೨೩.೪೫"); got != "123.45" {
		t.Fatalf("got %q, want 123.45", got)
	}
	if got := NormalizeKannadaDigits("೦೯"); got != "09" {
		t.Fatalf("got %q, want 09", got)
	}
}

func TestNormalizeKannadaNFC(t *testing.T) {
	decomposed := "\uFEFFಕ\u0CC6\u0CD5ಸ\r\n" // BOM + ಕೆ + ೕ -> ಕೇ
	want := "ಕ\u0CC7ಸ\n"
	if got := NormalizeKannadaNFC(decomposed); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
