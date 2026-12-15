package slugify

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/dlclark/regexp2"
)

type compiledRegexp struct {
	re2 *regexp.Regexp
	re  *regexp2.Regexp
}

var defaultCompiledRegexp = &compiledRegexp{
	re2: regexp.MustCompile(`[^A-Za-z0-9]+`),
}

func compilePattern(pattern string, timeout time.Duration) (*compiledRegexp, error) {
	if pattern == "" {
		return nil, fmt.Errorf("%w: pattern is empty", ErrInvalidRegexp)
	}
	if pattern == LowercaseNumbersDashes {
		return defaultCompiledRegexp, nil
	}

	body, flags, delimited := parsePCRE(pattern)
	if delimited && body == "" {
		return nil, fmt.Errorf("%w: empty pattern body", ErrInvalidRegexp)
	}

	var (
		caseInsensitive bool
		multiline       bool
		dotAll          bool
		ungreedy        bool
		extended        bool
		unicodeMode     bool
	)
	for i := 0; i < len(flags); i++ {
		switch flags[i] {
		case 'i':
			caseInsensitive = true
		case 'm':
			multiline = true
		case 's':
			dotAll = true
		case 'U':
			ungreedy = true
		case 'x':
			extended = true
		case 'u':
			unicodeMode = true
		default:
			return nil, fmt.Errorf("%w: unsupported PCRE modifier %q", ErrInvalidRegexp, flags[i])
		}
	}

	// Prefer Go's linear-time RE2 engine when the pattern does not need PCRE
	// extensions such as lookaround or extended mode (/x). Under PCRE /u mode,
	// expand Unicode shorthand classes (\d, \w, \s) so RE2 matches Unicode
	// digits, letters/numbers, and separators while preserving /uU support.
	if !extended {
		re2Body := body
		if unicodeMode {
			re2Body = rewriteUnicodeShorthands(re2Body)
		}
		re2Pattern := applyRE2Flags(re2Body, caseInsensitive, multiline, dotAll, ungreedy)
		if re2, err := regexp.Compile(re2Pattern); err == nil {
			return &compiledRegexp{re2: re2}, nil
		}
	}

	// Fall back to regexp2 for PCRE features not supported by RE2 (for example
	// lookbehind/lookahead such as /(?<=[[:^upper:]])(?=[[:upper:]])/).
	if ungreedy {
		return nil, fmt.Errorf("%w: PCRE modifier 'U' is not supported with backtracking expressions", ErrInvalidRegexp)
	}
	translated := translatePOSIXClasses(body, unicodeMode)
	opts := regexp2.RegexOptions(regexp2.None)
	if caseInsensitive {
		opts |= regexp2.IgnoreCase
	}
	if multiline {
		opts |= regexp2.Multiline
	}
	if dotAll {
		opts |= regexp2.Singleline
	}
	if extended {
		opts |= regexp2.IgnorePatternWhitespace
	}
	re, err := regexp2.Compile(translated, opts)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidRegexp, err)
	}
	if timeout <= 0 {
		timeout = DefaultRegexpTimeout
	}
	re.MatchTimeout = timeout
	return &compiledRegexp{re: re}, nil
}

func (c *compiledRegexp) replaceAllLiteral(input, sep string) (string, error) {
	if c.re2 != nil {
		return c.re2.ReplaceAllLiteralString(input, sep), nil
	}
	out, err := c.re.ReplaceFunc(input, func(regexp2.Match) string {
		return sep
	}, -1, -1)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrRegexpTimeout, err)
	}
	return out, nil
}

func applyRE2Flags(body string, i, m, s, u bool) string {
	var b strings.Builder
	if i {
		b.WriteByte('i')
	}
	if m {
		b.WriteByte('m')
	}
	if s {
		b.WriteByte('s')
	}
	if u {
		b.WriteByte('U')
	}
	if b.Len() == 0 {
		return body
	}
	return "(?" + b.String() + ")" + body
}

// parsePCRE splits a PHP PCRE delimited expression such as "/[^A-Za-z0-9]+/u"
// into its body and flag string. If pattern does not use a recognized PCRE
// delimiter pair, it is returned unchanged with delimited=false.
func parsePCRE(pattern string) (body, flags string, delimited bool) {
	if len(pattern) < 2 {
		return pattern, "", false
	}
	open := pattern[0]
	var closeDelim byte
	switch open {
	case '/', '#', '~', '!', '%', '@', '|', ';':
		closeDelim = open
	case '{':
		closeDelim = '}'
	default:
		return pattern, "", false
	}

	// Trim trailing ASCII flag letters to locate the candidate closing delimiter.
	end := len(pattern)
	for end > 1 && isASCIILetter(pattern[end-1]) {
		end--
	}
	closeIdx := end - 1
	if closeIdx <= 0 || pattern[closeIdx] != closeDelim {
		return pattern, "", false
	}
	// Ensure the closing delimiter is not escaped by an odd run of backslashes.
	backslashes := 0
	for j := closeIdx - 1; j > 0 && pattern[j] == '\\'; j-- {
		backslashes++
	}
	if backslashes%2 == 1 {
		return pattern, "", false
	}

	rawBody := pattern[1:closeIdx]
	flags = pattern[end:]
	// Keep escaping intact for regex metacharacter delimiters such as '|'
	// so `|a\|b|` continues to match a literal pipe instead of alternation.
	if open == closeDelim && open != '|' {
		rawBody = unescapeDelimiter(rawBody, closeDelim)
	}
	return rawBody, flags, true
}

// rewriteUnicodeShorthands expands PCRE /u shorthand character classes (\d, \D,
// \w, \W, \s, \S) into Unicode property equivalents for Go's RE2 engine.
func rewriteUnicodeShorthands(pattern string) string {
	if !strings.ContainsRune(pattern, '\\') {
		return pattern
	}
	var b strings.Builder
	b.Grow(len(pattern))
	inClass := false
	classStart := 0
	for i := 0; i < len(pattern); {
		if pattern[i] == '\\' && i+1 < len(pattern) {
			next := pattern[i+1]
			if next == 'Q' {
				end := strings.Index(pattern[i+2:], `\E`)
				if end >= 0 {
					b.WriteString(pattern[i : i+2+end+2])
					i += 2 + end + 2
					continue
				}
				b.WriteString(pattern[i:])
				return b.String()
			}
			switch next {
			case 'd':
				b.WriteString(`\p{Nd}`)
				i += 2
				continue
			case 'D':
				b.WriteString(`\P{Nd}`)
				i += 2
				continue
			case 'w':
				if inClass {
					b.WriteString(`\p{L}\p{N}_`)
				} else {
					b.WriteString(`[\p{L}\p{N}_]`)
				}
				i += 2
				continue
			case 'W':
				if inClass {
					b.WriteString(`\W`)
				} else {
					b.WriteString(`[^\p{L}\p{N}_]`)
				}
				i += 2
				continue
			case 's':
				if inClass {
					b.WriteString(`\s\p{Z}`)
				} else {
					b.WriteString(`[\s\p{Z}]`)
				}
				i += 2
				continue
			case 'S':
				if inClass {
					b.WriteString(`\S`)
				} else {
					b.WriteString(`[^\s\p{Z}]`)
				}
				i += 2
				continue
			}
			b.WriteByte('\\')
			b.WriteByte(next)
			i += 2
			continue
		}
		if !inClass && pattern[i] == '[' {
			inClass = true
			classStart = i + 1
			if classStart < len(pattern) && pattern[classStart] == '^' {
				classStart++
			}
			b.WriteByte('[')
			i++
			continue
		}
		if inClass && pattern[i] == '[' && i+1 < len(pattern) && pattern[i+1] == ':' {
			if closePos := strings.Index(pattern[i+2:], ":]"); closePos >= 0 {
				b.WriteString(pattern[i : i+2+closePos+2])
				i += 2 + closePos + 2
				continue
			}
		}
		if inClass && pattern[i] == ']' && i > classStart {
			inClass = false
		}
		b.WriteByte(pattern[i])
		i++
	}
	return b.String()
}

func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func unescapeDelimiter(s string, delim byte) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			if s[i+1] == delim {
				b.WriteByte(delim)
				i++
				continue
			}
			// Preserve escaped backslashes and other escapes intact.
			b.WriteByte('\\')
			b.WriteByte(s[i+1])
			i++
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// translatePOSIXClasses converts POSIX bracket expressions such as
// [[:upper:]] and [[:^upper:]] into character classes supported by regexp2.
func translatePOSIXClasses(pattern string, unicodeMode bool) string {
	if !strings.Contains(pattern, "[:") {
		return pattern
	}

	var out strings.Builder
	out.Grow(len(pattern))
	for i := 0; i < len(pattern); {
		if pattern[i] == '\\' && i+1 < len(pattern) {
			out.WriteByte(pattern[i])
			out.WriteByte(pattern[i+1])
			i += 2
			continue
		}
		if pattern[i] != '[' {
			out.WriteByte(pattern[i])
			i++
			continue
		}

		// Parse the entire character class [...] so POSIX sub-expressions inside
		// it are rewritten accurately.
		end := findCharClassEnd(pattern, i)
		if end < 0 {
			out.WriteByte(pattern[i])
			i++
			continue
		}
		out.WriteString(rewriteCharClass(pattern[i:end+1], unicodeMode))
		i = end + 1
	}
	return out.String()
}

func findCharClassEnd(s string, start int) int {
	i := start + 1
	if i < len(s) && s[i] == '^' {
		i++
	}
	if i < len(s) && s[i] == ']' {
		i++
	}
	for i < len(s) {
		if s[i] == '\\' && i+1 < len(s) {
			i += 2
			continue
		}
		if s[i] == '[' && i+1 < len(s) && s[i+1] == ':' {
			closePos := strings.Index(s[i+2:], ":]")
			if closePos >= 0 {
				i += 2 + closePos + 2
				continue
			}
		}
		if s[i] == ']' {
			return i
		}
		i++
	}
	return -1
}

func rewriteCharClass(cls string, unicodeMode bool) string {
	// Fast path for sole POSIX expression: [[:upper:]], [[:^upper:]], [^[:upper:]].
	inner := cls[1 : len(cls)-1]
	outerNeg := false
	if strings.HasPrefix(inner, "^") {
		outerNeg = true
		inner = inner[1:]
	}
	if strings.HasPrefix(inner, "[:") && strings.HasSuffix(inner, ":]") && strings.Count(inner, "[:") == 1 {
		name := inner[2 : len(inner)-2]
		innerNeg := false
		if strings.HasPrefix(name, "^") {
			innerNeg = true
			name = name[1:]
		}
		if content, ok := posixClassContent(name, unicodeMode); ok {
			if outerNeg != innerNeg {
				return "[^" + content + "]"
			}
			return "[" + content + "]"
		}
	}

	var b strings.Builder
	b.Grow(len(cls))
	b.WriteByte('[')
	if outerNeg {
		b.WriteByte('^')
	}
	for i := 0; i < len(inner); {
		if inner[i] == '\\' && i+1 < len(inner) {
			b.WriteByte(inner[i])
			b.WriteByte(inner[i+1])
			i += 2
			continue
		}
		if strings.HasPrefix(inner[i:], "[:") {
			closePos := strings.Index(inner[i+2:], ":]")
			if closePos >= 0 {
				name := inner[i+2 : i+2+closePos]
				if content, ok := posixClassContent(name, unicodeMode); ok {
					b.WriteString(content)
					i += 2 + closePos + 2
					continue
				}
			}
		}
		b.WriteByte(inner[i])
		i++
	}
	b.WriteByte(']')
	return b.String()
}

func posixClassContent(name string, unicodeMode bool) (string, bool) {
	if unicodeMode {
		switch name {
		case "upper":
			return `\p{Lu}`, true
		case "lower":
			return `\p{Ll}`, true
		case "alpha":
			return `\p{L}`, true
		case "alnum":
			return `\p{L}\p{Nd}`, true
		case "digit":
			return `\p{Nd}`, true
		case "space":
			return `\s`, true
		}
	}
	switch name {
	case "upper":
		return `A-Z`, true
	case "lower":
		return `a-z`, true
	case "alpha":
		return `A-Za-z`, true
	case "alnum":
		return `A-Za-z0-9`, true
	case "digit":
		return `0-9`, true
	case "xdigit":
		return `0-9A-Fa-f`, true
	case "space":
		return `\t\n\v\f\r `, true
	case "blank":
		return `\t `, true
	case "ascii":
		return `\x00-\x7F`, true
	case "word":
		return `0-9A-Za-z_`, true
	case "cntrl":
		return `\x00-\x1F\x7F`, true
	case "graph":
		return `\x21-\x7E`, true
	case "print":
		return `\x20-\x7E`, true
	case "punct":
		return `!"#$%&'()*+,\-./:;<=>?@\[\]^_` + "`" + `{|}~`, true
	default:
		return "", false
	}
}
