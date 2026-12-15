package slugify

import "strings"

// stripTags removes HTML comments, PHP processing instructions, declarations,
// and HTML tags from s, matching the observable behaviour of PHP's
// strip_tags($s) with no allowed tags.
func stripTags(s string) string {
	if !strings.ContainsRune(s, '<') {
		return s
	}

	var out strings.Builder
	out.Grow(len(s))

	const (
		stateText = iota
		stateTag
		stateComment
		statePHP
		stateDecl
	)

	state := stateText
	var quote byte

	for i := 0; i < len(s); i++ {
		c := s[i]
		switch state {
		case stateText:
			if c != '<' {
				out.WriteByte(c)
				continue
			}
			// A '<' at EOF or followed by ASCII whitespace is literal text.
			if i+1 >= len(s) || isTagSpace(s[i+1]) {
				out.WriteByte(c)
				continue
			}
			if strings.HasPrefix(s[i:], "<!--") {
				state = stateComment
				i += 3
				continue
			}
			if s[i+1] == '?' {
				state = statePHP
				quote = 0
				i++
				continue
			}
			if s[i+1] == '!' {
				state = stateDecl
				quote = 0
				i++
				continue
			}
			state = stateTag
			quote = 0

		case stateTag:
			if quote != 0 {
				if c == quote {
					quote = 0
				}
				continue
			}
			switch c {
			case '"', '\'':
				quote = c
			case '>':
				state = stateText
			case '<':
				// Unquoted '<' inside an unclosed tag: in PHP strip_tags, a
				// nested unquoted '<' invalidates the tag and discards through
				// EOF unless closed properly in comment/PHP state. Keep
				// consuming until EOF to match PHP's observed output on
				// inputs such as "a<<b>c".
				return out.String()
			}

		case stateComment:
			if c == '-' && strings.HasPrefix(s[i:], "-->") {
				state = stateText
				i += 2
			}

		case statePHP:
			if quote != 0 {
				if c == '\\' && i+1 < len(s) {
					i++
					continue
				}
				if c == quote {
					quote = 0
				}
				continue
			}
			switch c {
			case '"', '\'':
				quote = c
			case '?':
				if i+1 < len(s) && s[i+1] == '>' {
					state = stateText
					i++
				}
			}

		case stateDecl:
			if quote != 0 {
				if c == quote {
					quote = 0
				}
				continue
			}
			switch c {
			case '"', '\'':
				quote = c
			case '>':
				state = stateText
			}
		}
	}

	return out.String()
}

func isTagSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f' || b == '\v'
}
