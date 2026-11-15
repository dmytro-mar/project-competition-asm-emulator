package asm

import (
	"fmt"
	"strconv"
	"strings"
)

type tokenKind int

const (
	tokName tokenKind = iota
	tokNumber
	tokString
	tokComma
)

type token struct {
	kind tokenKind
	text string
	num  int
	str  string
}

func (t token) String() string {
	switch t.kind {
	case tokString:
		return strconv.Quote(t.str)
	case tokComma:
		return "\",\""
	default:
		return fmt.Sprintf("%q", t.text)
	}
}

func lex(line string) ([]token, error) {
	var tokens []token

	for i := 0; i < len(line); {
		c := line[i]

		switch {
		case c == ';':
			return tokens, nil

		case c == ' ' || c == '\t' || c == '\r':
			i++

		case c == ',':
			tokens = append(tokens, token{kind: tokComma, text: ","})
			i++

		case c == '"':
			s, n, err := lexString(line[i:])
			if err != nil {
				return nil, err
			}

			tokens = append(tokens, token{kind: tokString, text: line[i : i+n], str: s})
			i += n

		case c == '#' || c == '-' || isDigit(c):
			end := i + 1
			if c == '#' && end < len(line) && line[end] == '-' {
				end++
			}

			end += scan(line[end:], isNameChar)
			text := line[i:end]

			num, err := parseDecimal(text)
			if err != nil {
				return nil, err
			}

			tokens = append(tokens, token{kind: tokNumber, text: text, num: num})
			i = end

		case c == '.' || isWordStart(c):
			n := scan(line[i+1:], isNameChar) + 1
			text := line[i : i+n]

			// lc3as reads any word that is x followed by hex digits as a number, so a label can never be named xABC.
			if num, ok := parseHex(text); ok {
				tokens = append(tokens, token{kind: tokNumber, text: text, num: num})
			} else {
				tokens = append(tokens, token{kind: tokName, text: text})
			}

			i += n

		default:
			return nil, fmt.Errorf("unexpected character %q", c)
		}
	}

	return tokens, nil
}

func parseDecimal(text string) (int, error) {
	digits := strings.TrimPrefix(text, "#")

	n, err := strconv.ParseInt(digits, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid number %q", text)
	}

	return int(n), nil
}

func parseHex(text string) (int, bool) {
	if len(text) < 2 || (text[0] != 'x' && text[0] != 'X') {
		return 0, false
	}

	n, err := strconv.ParseUint(text[1:], 16, 32)
	if err != nil {
		return 0, false
	}

	return int(n), true
}

func lexString(s string) (string, int, error) {
	var b strings.Builder

	for i := 1; i < len(s); i++ {
		switch c := s[i]; c {
		case '"':
			return b.String(), i + 1, nil

		case '\\':
			i++
			if i == len(s) {
				return "", 0, fmt.Errorf("unterminated string")
			}

			esc, ok := escapes[s[i]]
			if !ok {
				return "", 0, fmt.Errorf("unknown escape \\%c in string", s[i])
			}

			b.WriteByte(esc)

		default:
			b.WriteByte(c)
		}
	}

	return "", 0, fmt.Errorf("unterminated string")
}

var escapes = map[byte]byte{'n': '\n', 't': '\t', 'r': '\r', '0': 0, '"': '"', '\\': '\\'}

func scan(s string, ok func(byte) bool) int {
	n := 0
	for n < len(s) && ok(s[n]) {
		n++
	}

	return n
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isWordStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isNameChar(c byte) bool { return isWordStart(c) || isDigit(c) }
