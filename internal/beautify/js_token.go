// Adapted from js-beautify 2.0.3 javascript/tokenizer.js (MIT). See NOTICE.

package beautify

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
)

var jsDirective = regexp.MustCompile(`^/\* beautify( \w+:\w+)+ \*/`)
var jsIgnoreEnd = regexp.MustCompile(`/\*[` + jswhite.Class + `]beautify[` + jswhite.Class + `]ignore:end[` + jswhite.Class + `]\*/`)

type jsToken struct {
	kind, text, ws string
	newlines       int
	prev, opened   *jsToken
	notes          []*jsToken
}

var jsNumber = regexp.MustCompile(`^(?:0[xX][\da-fA-F_]*n?|0[oO][0-7_]*n?|0[bB][01_]*n?|\d[\d_]*n|(?:\.\d[\d_]*|\d[\d_]*\.?[\d_]*)(?:[eE][+-]?[\d_]+)?)`)

const jsEscape = `\\u(?:[a-fA-F0-9]{4}|\{[a-fA-F0-9]+\})`

var jsIdentifier = regexp.MustCompile(`^(?:` + jsEscape + `|[#@$\pL\p{Nl}_])(?:` + jsEscape + `|[$_\pL\p{Nl}\p{Mn}\p{Mc}\p{Nd}\p{Pc}\x{200C}\x{200D}])*`)
var jsDigits = regexp.MustCompile(`^[0-9]+$`)
var lineStarters = strings.Split("continue,try,throw,return,var,let,const,if,switch,case,default,for,while,break,function,import,export", ",")
var jsReserved = append(slices.Clone(lineStarters), strings.Split("do,in,of,else,get,set,new,catch,finally,typeof,yield,async,await,from,as,class,extends", ",")...)
var jsPunct = strings.Split("?. >>>= ... >>= <<= === >>> !== **= &&= ??= ||= => ^= :: /= << <= == && -= >= >> != -- += ** || ?? ++ %= &= *= |= |> = ! ? > < : / ^ - + * & % ~ |", " ")
var jsSingles = map[byte]string{'(': "START_EXPR", '[': "START_EXPR", ')': "END_EXPR", ']': "END_EXPR", '{': "START_BLOCK", '}': "END_BLOCK", ';': "SEMICOLON", ',': "COMMA"}

func inArray(s string, a []string) bool      { return slices.Contains(a, s) }
func reservedWord(t *jsToken, s string) bool { return t != nil && t.kind == "RESERVED" && t.text == s }
func reservedArray(t *jsToken, a []string) bool {
	return t != nil && t.kind == "RESERVED" && inArray(t.text, a)
}

func jsRegexAllowed(t *jsToken) bool {
	return reservedArray(t, []string{"return", "case", "throw", "else", "do", "typeof", "yield"}) || t.text == ")" && t.opened != nil && reservedArray(t.opened.prev, []string{"if", "while", "for"}) || inArray(t.kind, []string{"START_EXPR", "START_BLOCK", "START", "END_BLOCK", "OPERATOR", "EQUALS", "EOF", "SEMICOLON", "COMMA"})
}

func jsQuoted(s string) int {
	delim := s[0]
	for i := 1; i < len(s); i++ {
		c := s[i]
		if c == '\\' {
			i++
			continue
		}
		if c == delim {
			return i + 1
		}
		if c == '\n' {
			return i
		}
	}
	return len(s)
}

// Odd levels read template text, even levels read interpolated expressions.
// Use a depth counter so nested template literals need no recursive calls.
func jsTemplate(s string) int {
	level := 1
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case 96:
			if level%2 == 0 {
				level++
			} else {
				level--
			}
		case '$':
			if level%2 != 0 && strings.HasPrefix(s[i:], "${") {
				level++
				i++
			}
		case '}':
			if level%2 == 0 {
				level--
			}
		}
		if level == 0 {
			return i + 1
		}
	}
	return len(s)
}

func jsRegexp(s string) int {
	class := false
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '\n':
			return i
		case '\\':
			if i+1 < len(s) && s[i+1] != '\n' {
				i++
			}
		case '[':
			class = true
		case ']':
			class = false
		case '/':
			if !class {
				return i + 1 + len(jsIdentifier.FindString(s[i+1:]))
			}
		}
	}
	return len(s)
}

func jsNext(s string, prev *jsToken, htmlComment *bool) (string, int) {
	if s == "" {
		return "EOF", 0
	}
	c := s[0]
	switch {
	case strings.HasPrefix(s, "#include") || prev.kind == "START" && strings.HasPrefix(s, "#!"):
		return "UNKNOWN", until(s, 0, "\n")
	case prev.kind == "START" && strings.HasPrefix(s, "<!--"):
		*htmlComment = true
		return "COMMENT", len(strings.SplitN(s, "\n", 2)[0])
	case *htmlComment && strings.HasPrefix(s, "-->"):
		*htmlComment = false
		return "COMMENT", 3
	case c == '#' && len(s) > 1 && s[1] >= '0' && s[1] <= '9':
		i := strings.IndexAny(s[1:], "#=") + 1
		if i == 0 {
			return "WORD", len(s)
		}
		if s[i] == '#' {
			return "WORD", i + 1
		}
		i++
		if strings.HasPrefix(s[i:], "[]") || strings.HasPrefix(s[i:], "{}") {
			i += 2
		}
		return "WORD", i
	case c == 96:
		return "STRING", jsTemplate(s)
	case c == '"' || c == 39:
		return "STRING", jsQuoted(s)
	case strings.HasPrefix(s, "#{"):
		return "START_BLOCK", 2
	}
	if word := jsIdentifier.FindString(s); word != "" {
		if prev.kind != "DOT" && !reservedArray(prev, []string{"set", "get"}) && inArray(word, jsReserved) {
			if (word == "in" || word == "of") && (prev.kind == "WORD" || prev.kind == "STRING") {
				return "OPERATOR", len(word)
			}
			return "RESERVED", len(word)
		}
		return "WORD", len(word)
	}
	if num := jsNumber.FindString(s); num != "" {
		return "WORD", len(num)
	}
	if k := jsSingles[c]; k != "" {
		return k, 1
	}
	switch {
	case c == '.' && !strings.HasPrefix(s, ".."):
		return "DOT", 1
	case strings.HasPrefix(s, "//"):
		return "COMMENT", len(strings.SplitN(s, "\n", 2)[0])
	case strings.HasPrefix(s, "/*"):
		i := until(s, 2, "*/")
		if strings.Contains(jsDirective.FindString(s[:i]), " ignore:start ") {
			if m := jsIgnoreEnd.FindStringIndex(s[i:]); m != nil {
				i += m[1]
			} else {
				i = len(s)
			}
		}
		return "BLOCK_COMMENT", i
	case c == '/' && jsRegexAllowed(prev):
		return "STRING", jsRegexp(s)
	}
	for _, op := range jsPunct {
		if strings.HasPrefix(s, op) {
			if op == "=" {
				return "EQUALS", 1
			}
			if op == "?." {
				if len(s) > 2 && s[2] >= '0' && s[2] <= '9' {
					continue
				}
				return "DOT", 2
			}
			return "OPERATOR", len(op)
		}
	}
	_, size := utf8.DecodeRuneInString(s)
	return "UNKNOWN", size
}

func jsTokens(s string) []*jsToken {
	var tokens, stack, notes []*jsToken
	prev := &jsToken{kind: "START"}
	htmlComment := false
	for {
		v := strings.TrimLeftFunc(s, func(r rune) bool { return r == 0x180e || r != '\f' && r != '\v' && jswhite.Is(r) })
		ws := s[:len(s)-len(v)]
		kind, size := jsNext(v, prev, &htmlComment)
		t := &jsToken{kind: kind, text: v[:size], prev: prev, ws: ws[strings.LastIndexByte(ws, '\n')+1:], newlines: strings.Count(ws, "\n")}
		s = v[size:]
		switch kind {
		case "COMMENT", "BLOCK_COMMENT", "UNKNOWN":
			if kind == "UNKNOWN" && strings.HasPrefix(t.text, "#") {
				t.text = jswhite.Trim(t.text) + "\n"
			}
			notes = append(notes, t)
			continue
		case "START_BLOCK", "START_EXPR":
			stack = append(stack, t)
		case "END_BLOCK", "END_EXPR":
			if i := len(stack) - 1; i >= 0 && inArray(stack[i].text+t.text, []string{"()", "[]", "{}"}) {
				t.opened = stack[i]
				stack = stack[:i]
			}
		}
		t.notes = notes
		notes = nil
		tokens = append(tokens, t)
		prev = t
		if kind == "EOF" {
			return tokens
		}
	}
}
