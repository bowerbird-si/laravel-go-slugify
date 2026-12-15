package slugify

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// lowerUnicode converts s to lowercase following Unicode full case mapping
// (matching PHP's mb_strtolower($s, 'UTF-8') for SpecialCasing rules such as
// U+0130 LATIN CAPITAL LETTER I WITH DOT ABOVE and final Greek sigma U+03A3).
func lowerUnicode(s string) string {
	// Fast path for pure ASCII.
	hasNonASCII := false
	hasUpperASCII := false
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b >= utf8.RuneSelf {
			hasNonASCII = true
			break
		}
		if b >= 'A' && b <= 'Z' {
			hasUpperASCII = true
		}
	}
	if !hasNonASCII {
		if !hasUpperASCII {
			return s
		}
		buf := make([]byte, len(s))
		for i := 0; i < len(s); i++ {
			b := s[i]
			if b >= 'A' && b <= 'Z' {
				b += 'a' - 'A'
			}
			buf[i] = b
		}
		return string(buf)
	}

	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			b.WriteByte(s[i])
			i++
			continue
		}
		switch r {
		case '\u0130': // LATIN CAPITAL LETTER I WITH DOT ABOVE
			b.WriteString("i\u0307")
		case '\u03A3': // GREEK CAPITAL LETTER SIGMA
			if isFinalSigma(s, i, i+size) {
				b.WriteRune('\u03C2')
			} else {
				b.WriteRune('\u03C3')
			}
		default:
			b.WriteRune(unicode.ToLower(r))
		}
		i += size
	}
	return b.String()
}

// isFinalSigma implements Unicode SpecialCasing's Final_Sigma context:
// preceded by a cased character (ignoring case-ignorable characters) and not
// followed by a cased character (ignoring case-ignorable characters).
func isFinalSigma(s string, pos, after int) bool {
	// Check backwards for a cased rune.
	preceded := false
	for i := pos; i > 0; {
		r, size := utf8.DecodeLastRuneInString(s[:i])
		i -= size
		if isCaseIgnorable(r) {
			continue
		}
		preceded = isCased(r)
		break
	}
	if !preceded {
		return false
	}
	// Check forwards for a cased rune.
	for i := after; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		if isCaseIgnorable(r) {
			continue
		}
		if isCased(r) {
			return false
		}
		break
	}
	return true
}

func isCased(r rune) bool {
	return unicode.IsUpper(r) || unicode.IsLower(r) || unicode.IsTitle(r)
}

func isCaseIgnorable(r rune) bool {
	if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) ||
		unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Lm, r) ||
		unicode.Is(unicode.Sk, r) {
		return true
	}
	// Word_Break=MidLetter / MidNumLet / Single_Quote characters that are
	// Case_Ignorable in Unicode DerivedCoreProperties.txt (for example
	// apostrophes in "A'Σ" -> "a'ς").
	switch r {
	case '\'', '.', ':', '\u00B7', '\u0387', '\u05F4', '\u2018', '\u2019',
		'\u2024', '\u2027', '\uFE13', '\uFE52', '\uFE55', '\uFF07', '\uFF0E', '\uFF1A':
		return true
	}
	return false
}
