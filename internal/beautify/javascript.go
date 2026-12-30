// Adapted from js-beautify 2.0.3 javascript/beautifier.js (MIT). See NOTICE.

package beautify

import (
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
)

// Each nested expression, statement or block has its own printer state.
type jsFrame struct {
	parent                                       *jsFrame
	mode, lastWord                               string
	last                                         *jsToken
	level, lineIndentLevel, start                int
	ternaryDepth                                 int
	declarationStatement, declarationAssignment  bool
	multilineFrame                               bool
	ifBlock, elseBlock                           bool
	doBlock, doWhile, importBlock                bool
	inCaseStatement, inCase, caseBody, caseBlock bool
}
type jsPrinter struct {
	*output
	tokens  []*jsToken
	index   int
	prior   string
	f, prev *jsFrame
	raw     bool
}

var specialWords = jswhite.Fields("case return do if throw else await break continue async")
var newlineRestrictedTokens = jswhite.Fields("async break continue return throw yield")

func isExpression(m string) bool {
	return m == "Expression" || m == "ForInitializer" || m == "Conditional"
}

func isArray(m string) bool { return m == "ArrayLiteral" }
func (p *jsPrinter) peek(off ...int) *jsToken {
	i := p.index + 1
	if len(off) > 0 {
		i += off[0]
	}
	if i < 0 || i >= len(p.tokens) {
		return p.tokens[len(p.tokens)-1]
	}
	return p.tokens[i]
}

func (p *jsPrinter) setMode(mode string) {
	p.prev = p.f
	level := p.f.level
	if !p.empty() {
		level = max(level, p.f.lineIndentLevel)
	}
	p.f = &jsFrame{parent: p.f, mode: mode, last: p.f.last, lastWord: p.f.lastWord, level: level, lineIndentLevel: p.f.lineIndentLevel, start: len(p.lines)}
}

func (p *jsPrinter) restoreMode() {
	if p.f.parent.parent == nil {
		return
	}
	p.prev, p.f = p.f, p.f.parent
	if p.prev.mode == "Statement" && !p.prev.multilineFrame {
		for i := p.prev.start; i < len(p.lines); i++ {
			if p.lines[i].indent > 0 {
				p.lines[i].indent--
			}
		}
	}
}

func (p *jsPrinter) indent() { p.f.level++ }
func (p *jsPrinter) deindent() {
	if p.f.level > p.f.parent.level {
		p.f.level--
	}
}

func (p *jsPrinter) nl(opts ...bool) {
	if p.raw {
		return
	}
	if len(opts) < 2 || !opts[1] {
		l := p.f.last
		if !inArray(l.text, []string{";", ",", "="}) && (l.kind != "OPERATOR" || l.text == "--" || l.text == "++") {
			for p.f.mode == "Statement" && !(p.f.ifBlock && reservedWord(p.peek(), "else")) && !p.f.doBlock {
				p.restoreMode()
			}
		}
	}
	before := len(p.lines)
	p.newline(len(opts) > 0 && opts[0])
	if len(p.lines) > before {
		p.f.multilineFrame = true
	}
}

func (p *jsPrinter) wrap(force bool) {
	if force && !p.empty() {
		p.nl(false, true)
	}
}

func (p *jsPrinter) write(t *jsToken) {
	if p.raw {
		for i := 0; i < t.newlines; i++ {
			p.newline(true)
		}
		p.space = false
		p.token(t.ws+t.text, -1)
		return
	}
	if p.empty() && len(p.lines) > 1 {
		p.f.lineIndentLevel = p.f.level
	}
	p.token(t.text, p.f.level)
}

func (p *jsPrinter) comments(t *jsToken, opts ...bool) {
	preserve := len(opts) > 0 && opts[0]
	for _, c := range t.notes {
		switch c.kind {
		case "COMMENT":
			p.handleComment(c, preserve)
		case "BLOCK_COMMENT":
			p.blockComment(c, preserve)
		default:
			p.write(c)
			if strings.HasSuffix(c.text, "\n") {
				p.nl(false, preserve)
			}
		}
	}
}

func (p *jsPrinter) blockComment(t *jsToken, preserve bool) {
	directive := jsDirective.FindString(t.text)
	if p.raw {
		p.write(t)
		if strings.Contains(directive, " preserve:end ") {
			p.raw = false
		}
		return
	}
	if directive != "" {
		p.nl(false, preserve)
		p.write(t)
		p.raw = strings.Contains(directive, " preserve:start ")
		p.nl(false, true)
		return
	}
	if t.newlines == 0 && !strings.Contains(t.text, "\n") {
		p.space = true
		p.write(t)
		p.space = true
		return
	}
	lines := strings.Split(t.text, "\n")
	p.nl(false, preserve)
	p.token(lines[0], p.f.level)
	p.nl(false, preserve)
	stars, aligned := true, true
	for _, l := range lines[1:] {
		stars = stars && strings.HasPrefix(jswhite.Trim(l), "*")
		aligned = aligned && (l == "" || strings.HasPrefix(l, t.ws))
	}
	for _, l := range lines[1:] {
		if stars {
			p.token(" "+strings.TrimLeftFunc(l, jswhite.Is), p.f.level)
		} else if aligned && l != "" {
			if len(l) == len(t.ws) {
				p.token(p.base+strings.Repeat("  ", p.f.level), -1)
			} else {
				p.token(l[len(t.ws):], p.f.level)
			}
		} else {
			p.token(l, -1)
		}
		p.nl(true, preserve)
	}
}

// JavaScript uses MJML's two-space indentation without line wrapping.
func JavaScript(src string, limit int) (string, error) {
	s, o := start(src, limit)
	s = strings.NewReplacer("\u2028", "\n", "\u2029", "\n").Replace(s)
	p := &jsPrinter{output: o, tokens: jsTokens(s), f: &jsFrame{mode: "BlockStatement", last: &jsToken{kind: "START_BLOCK"}}}
	p.setMode("BlockStatement")
	for i, t := range p.tokens {
		p.index = i
		switch t.kind {
		case "START_EXPR":
			p.handleStartExpr(t)
		case "END_EXPR":
			p.handleEndExpr(t)
		case "START_BLOCK":
			p.handleStartBlock(t)
		case "END_BLOCK":
			p.handleEndBlock(t)
		case "WORD", "RESERVED":
			p.handleWord(t)
		case "SEMICOLON":
			p.handleSemicolon(t)
		case "STRING":
			p.handleString(t)
		case "EQUALS":
			p.handleEquals(t)
		case "COMMA":
			p.handleComma(t)
		case "OPERATOR":
			p.handleOperator(t)
		case "DOT":
			p.handleDot(t)
		case "EOF":
			for p.f.mode == "Statement" {
				p.restoreMode()
			}
			p.comments(t)
		}
		p.prior = p.f.last.text
		p.f.last = t
		if p.used > limit {
			return "", ErrLimit
		}
	}
	return o.result()
}

func removeRedundantIndentation(o *output, f *jsFrame) {
	if f.multilineFrame || f.mode == "ForInitializer" || f.mode == "Conditional" {
		return
	}
	for i := f.start; i < len(o.lines); i++ {
		if o.lines[i].indent > 0 {
			o.lines[i].indent--
		}
	}
}
