// Adapted from js-beautify 2.0.3 javascript/beautifier.js (MIT). See NOTICE.
package beautify

import "strings"

func (p *jsPrinter) startOfObjectProperty() bool {
	return p.f.parent.mode == "ObjectLiteral" && p.f.mode == "Statement" && (p.f.last.text == ":" && p.f.ternaryDepth == 0 || reservedArray(p.f.last, []string{"get", "set"}))
}
func (p *jsPrinter) startOfStatement(t *jsToken) bool {
	start := false
	start = start || reservedArray(p.f.last, []string{"var", "let", "const"}) && t.kind == "WORD"
	start = start || reservedWord(p.f.last, "do")
	start = start || !(p.f.parent.mode == "ObjectLiteral" && p.f.mode == "Statement") && reservedArray(p.f.last, newlineRestrictedTokens) && t.newlines == 0
	start = start || reservedWord(p.f.last, "else") && !(reservedWord(t, "if") && len(t.notes) == 0)
	start = start || p.f.last.kind == "END_EXPR" && (p.prev.mode == "ForInitializer" || p.prev.mode == "Conditional")
	start = start || p.f.last.kind == "WORD" && p.f.mode == "BlockStatement" && !p.f.inCase && !(t.text == "--" || t.text == "++") && p.prior != "function" && t.kind != "WORD" && t.kind != "RESERVED"
	start = start || p.f.mode == "ObjectLiteral" && (p.f.last.text == ":" && p.f.ternaryDepth == 0 || reservedArray(p.f.last, []string{"get", "set"}))
	if start {
		p.setMode("Statement")
		p.indent()
		p.comments(t, true)
		if !p.startOfObjectProperty() {
			p.wrap(reservedArray(t, []string{"do", "for", "if", "while"}))
		}
		return true
	}
	return false
}
func (p *jsPrinter) handleStartExpr(t *jsToken) {
	if !p.startOfStatement(t) {
		p.comments(t)
	}
	nextMode := "Expression"
	if t.text == "[" {
		if p.f.last.kind == "WORD" || p.f.last.text == ")" {
			if reservedArray(p.f.last, lineStarters) {
				p.output.space = true
			}
			p.write(t)
			p.setMode(nextMode)
			p.indent()
			return
		}
		nextMode = "ArrayLiteral"
		if isArray(p.f.mode) {
			if p.f.last.text == "[" || p.f.last.text == "," && (p.prior == "]" || p.prior == "}") {
				p.nl()
			}
		}
		if !inArray(p.f.last.kind, []string{"START_EXPR", "END_EXPR", "WORD", "OPERATOR", "DOT"}) {
			p.output.space = true
		}
	} else {
		if p.f.last.kind == "RESERVED" {
			if p.f.last.text == "for" {
				p.output.space = true
				nextMode = "ForInitializer"
			} else if inArray(p.f.last.text, []string{"if", "while", "switch"}) {
				p.output.space = true
				nextMode = "Conditional"
			} else if inArray(p.f.lastWord, []string{"await", "async"}) {
				p.output.space = true
			} else if p.f.last.text == "import" && t.ws == "" {
				p.output.space = false
			} else if inArray(p.f.last.text, lineStarters) || p.f.last.text == "catch" {
				p.output.space = true
			}

		} else if !(p.f.last.kind == "EQUALS" || p.f.last.kind == "OPERATOR") {
			if p.f.last.kind == "WORD" {
				p.output.space = false
			}
		}

		if p.f.last.kind == "RESERVED" && (p.f.lastWord == "function" || p.f.lastWord == "typeof") || p.f.last.text == "*" && (inArray(p.prior, []string{"function", "yield"}) || p.f.mode == "ObjectLiteral" && inArray(p.prior, []string{"{", ","})) {
			p.output.space = false
		}
	}
	if p.f.last.text == ";" || p.f.last.kind == "START_BLOCK" {
		p.nl()
	} else if p.f.last.kind == "END_EXPR" || p.f.last.kind == "START_EXPR" || p.f.last.kind == "END_BLOCK" || p.f.last.text == "." || p.f.last.kind == "COMMA" {
		p.wrap(t.newlines != 0)
	}

	p.write(t)
	p.setMode(nextMode)
	p.indent()
}
func (p *jsPrinter) handleEndExpr(t *jsToken) {
	for p.f.mode == "Statement" {
		p.restoreMode()
	}
	p.comments(t)
	if p.f.multilineFrame {
		p.wrap(t.text == "]" && isArray(p.f.mode))
	}
	p.deindent()
	p.write(t)
	p.restoreMode()
	removeRedundantIndentation(p.output, p.prev)
	if p.f.doWhile && p.prev.mode == "Conditional" {
		p.prev.mode = "Expression"
		p.f.doBlock = false
		p.f.doWhile = false
	}
}
func (p *jsPrinter) handleStartBlock(t *jsToken) {
	p.comments(t)
	nextToken := p.peek()
	secondToken := p.peek(1)
	if p.f.lastWord == "switch" && p.f.last.kind == "END_EXPR" {
		p.setMode("BlockStatement")
		p.f.inCaseStatement = true
	} else if p.f.caseBody {
		p.setMode("BlockStatement")
	} else if secondToken.kind != "EOF" && (inArray(secondToken.text, []string{":", ","}) && inArray(nextToken.kind, []string{"STRING", "WORD", "RESERVED"}) || inArray(nextToken.text, []string{"get", "set", "..."}) && inArray(secondToken.kind, []string{"WORD", "RESERVED"})) {
		if inArray(p.prior, []string{"class", "interface"}) && !inArray(secondToken.text, []string{":", ","}) {
			p.setMode("BlockStatement")
		} else {
			p.setMode("ObjectLiteral")
		}
	} else if p.f.last.kind == "OPERATOR" && p.f.last.text == "=>" {
		p.setMode("BlockStatement")
	} else if inArray(p.f.last.kind, []string{"EQUALS", "START_EXPR", "COMMA", "OPERATOR"}) || reservedArray(p.f.last, []string{"return", "throw", "import", "default"}) {
		p.setMode("ObjectLiteral")
	} else {
		p.setMode("BlockStatement")
	}

	if reservedArray(p.f.last.prev, []string{"class", "extends"}) {
		p.f.classStartBlock = true
	}
	emptyBraces := len(nextToken.notes) == 0 && nextToken.text == "}"
	if isArray(p.prev.mode) && (p.f.last.kind == "START_EXPR" || p.f.last.kind == "COMMA") {
		if p.f.last.kind == "COMMA" {
			p.output.space = true
		}
		if p.f.last.kind == "COMMA" || p.f.last.kind == "START_EXPR" && p.f.inlineFrame {
			p.prev.multilineFrame = p.prev.multilineFrame || p.f.multilineFrame
			p.f.multilineFrame = false
		}
	}
	if p.f.last.kind != "OPERATOR" && p.f.last.kind != "START_EXPR" {
		if inArray(p.f.last.kind, []string{"START_BLOCK", "SEMICOLON"}) && !p.f.inlineFrame {
			p.nl()
		} else {
			p.output.space = true
		}
	}
	p.write(t)
	p.indent()
	if !emptyBraces {
		p.nl()
	}
}
func (p *jsPrinter) handleEndBlock(t *jsToken) {
	p.comments(t)
	for p.f.mode == "Statement" {
		p.restoreMode()
	}
	emptyBraces := p.f.last.kind == "START_BLOCK"
	if p.f.inlineFrame && !emptyBraces {
		p.output.space = true
	} else if !emptyBraces {
		p.nl()
	}

	p.restoreMode()
	p.write(t)
}
func (p *jsPrinter) handleWord(t *jsToken) {
	if t.kind == "RESERVED" {
		if inArray(t.text, []string{"set", "get"}) && p.f.mode != "ObjectLiteral" {
			t.kind = "WORD"
		} else if t.text == "import" && inArray(p.peek().text, []string{"(", "."}) {
			t.kind = "WORD"
		} else if inArray(t.text, []string{"as", "from"}) && !p.f.importBlock {
			t.kind = "WORD"
		} else if p.f.mode == "ObjectLiteral" {
			nextToken := p.peek()
			if nextToken.text == ":" {
				t.kind = "WORD"
			}
		}

	}
	if p.startOfStatement(t) {
		if reservedArray(p.f.last, []string{"var", "let", "const"}) && t.kind == "WORD" {
			p.f.declarationStatement = true
		}
	} else if t.newlines != 0 && !isExpression(p.f.mode) && (p.f.last.kind != "OPERATOR" || (p.f.last.text == "--" || p.f.last.text == "++")) && p.f.last.kind != "EQUALS" && !reservedArray(p.f.last, []string{"var", "let", "const", "set", "get"}) {
		p.comments(t)
		p.nl()
	} else {
		p.comments(t)
	}

	if p.f.doBlock && !p.f.doWhile {
		if reservedWord(t, "while") {
			p.output.space = true
			p.write(t)
			p.output.space = true
			p.f.doWhile = true
			return
		} else {
			p.nl()
			p.f.doBlock = false
		}
	}
	if p.f.ifBlock {
		if !p.f.elseBlock && reservedWord(t, "else") {
			p.f.elseBlock = true
		} else {
			for p.f.mode == "Statement" {
				p.restoreMode()
			}
			p.f.ifBlock = false
			p.f.elseBlock = false
		}
	}
	if p.f.inCaseStatement && reservedArray(t, []string{"case", "default"}) {
		p.nl()
		if !p.f.caseBlock && p.f.caseBody {
			p.deindent()
		}
		p.f.caseBody = false
		p.write(t)
		p.f.inCase = true
		return
	}
	if reservedWord(t, "function") {
		if inArray(p.f.last.text, []string{"}", ";"}) || p.output.empty() && !(inArray(p.f.last.text, []string{"(", "[", "{", ":", "=", ","}) || p.f.last.kind == "OPERATOR") {
			if !p.output.blank() && len(t.notes) == 0 {
				p.nl()
				p.nl(true)
			}
		}
		if p.f.last.kind == "RESERVED" || p.f.last.kind == "WORD" {
			if reservedArray(p.f.last, []string{"get", "set", "new", "export"}) || reservedArray(p.f.last, newlineRestrictedTokens) {
				p.output.space = true
			} else if reservedWord(p.f.last, "default") && p.prior == "export" {
				p.output.space = true
			} else if p.f.last.text == "declare" {
				p.output.space = true
			} else {
				p.nl()
			}

		} else if p.f.last.kind == "OPERATOR" || p.f.last.text == "=" {
			p.output.space = true
		} else if !(!p.f.multilineFrame && (isExpression(p.f.mode) || isArray(p.f.mode))) {
			p.nl()
		}

		p.write(t)
		p.f.lastWord = t.text
		return
	}
	prefix := "NONE"
	if p.f.last.kind == "END_BLOCK" {
		if p.prev.inlineFrame {
			prefix = "SPACE"
		} else if !reservedArray(t, []string{"else", "catch", "finally", "from"}) {
			prefix = "NEWLINE"
		} else {
			prefix = "SPACE"
			p.output.space = true
		}

	} else if p.f.last.kind == "SEMICOLON" && p.f.mode == "BlockStatement" {
		prefix = "NEWLINE"
	} else if p.f.last.kind == "SEMICOLON" && isExpression(p.f.mode) {
		prefix = "SPACE"
	} else if p.f.last.kind == "STRING" {
		prefix = "NEWLINE"
	} else if p.f.last.kind == "RESERVED" || p.f.last.kind == "WORD" || p.f.last.text == "*" && (inArray(p.prior, []string{"function", "yield"}) || p.f.mode == "ObjectLiteral" && inArray(p.prior, []string{"{", ","})) {
		prefix = "SPACE"
	} else if p.f.last.kind == "START_BLOCK" {
		if p.f.inlineFrame {
			prefix = "SPACE"
		} else {
			prefix = "NEWLINE"
		}
	} else if p.f.last.kind == "END_EXPR" {
		p.output.space = true
		prefix = "NEWLINE"
	}

	if reservedArray(t, lineStarters) && p.f.last.text != ")" {
		if p.f.inlineFrame || p.f.last.text == "else" || p.f.last.text == "export" {
			prefix = "SPACE"
		} else {
			prefix = "NEWLINE"
		}
	}
	if reservedArray(t, []string{"else", "catch", "finally"}) {
		if !(p.f.last.kind == "END_BLOCK" && p.prev.mode == "BlockStatement") && !p.f.inlineFrame {
			p.nl()
		} else {
			p.trim()
			if p.current().last != "}" {
				p.nl()
			}
			p.output.space = true
		}
	} else if prefix == "NEWLINE" {
		if reservedArray(p.f.last, specialWords) {
			p.output.space = true
		} else if p.f.last.text == "declare" && reservedArray(t, []string{"var", "let", "const"}) {
			p.output.space = true
		} else if p.f.last.kind != "END_EXPR" {
			if (p.f.last.kind != "START_EXPR" || !reservedArray(t, []string{"var", "let", "const"})) && p.f.last.text != ":" {
				if reservedWord(t, "if") && reservedWord(t.prev, "else") {
					p.output.space = true
				} else {
					p.nl()
				}
			}
		} else if reservedArray(t, lineStarters) && p.f.last.text != ")" {
			p.nl()
		}

	} else if p.f.multilineFrame && isArray(p.f.mode) && p.f.last.text == "," && p.prior == "}" {
		p.nl()
	} else if prefix == "SPACE" {
		p.output.space = true
	}

	if t.prev.kind != "EOF" && (t.prev.kind == "WORD" || t.prev.kind == "RESERVED") {
		p.output.space = true
	}
	p.write(t)
	p.f.lastWord = t.text
	if t.kind == "RESERVED" {
		if t.text == "do" {
			p.f.doBlock = true
		} else if t.text == "if" {
			p.f.ifBlock = true
		} else if t.text == "import" {
			p.f.importBlock = true
		} else if p.f.importBlock && reservedWord(t, "from") {
			p.f.importBlock = false
		}

	}
}
func (p *jsPrinter) handleSemicolon(t *jsToken) {
	if p.startOfStatement(t) {
		p.output.space = false
	} else {
		p.comments(t)
	}
	nextToken := p.peek()
	for p.f.mode == "Statement" && !(p.f.ifBlock && reservedWord(nextToken, "else")) && !p.f.doBlock {
		p.restoreMode()
	}
	if p.f.importBlock {
		p.f.importBlock = false
	}
	p.write(t)
}
func (p *jsPrinter) handleString(t *jsToken) {
	if !(strings.HasPrefix(t.text, "`") && t.newlines == 0 && t.ws == "" && (t.prev.text == ")" || p.f.last.kind == "WORD")) {
		if p.startOfStatement(t) {
			p.output.space = true
		} else {
			p.comments(t)
			if p.f.last.kind == "RESERVED" || p.f.last.kind == "WORD" || p.f.inlineFrame {
				p.output.space = true
			} else if !(p.f.last.kind == "COMMA" || p.f.last.kind == "START_EXPR" || p.f.last.kind == "EQUALS" || p.f.last.kind == "OPERATOR") {
				if strings.HasPrefix(t.text, "`") && p.f.last.kind == "END_EXPR" && (t.prev.text == "]" || t.prev.text == ")") && t.newlines == 0 {
					p.output.space = true
				} else {
					p.nl()
				}
			}

		}
	}
	p.write(t)
}
func (p *jsPrinter) handleEquals(t *jsToken) {
	if !p.startOfStatement(t) {
		p.comments(t)
	}
	if p.f.declarationStatement {
		p.f.declarationAssignment = true
	}
	p.output.space = true
	p.write(t)
	p.output.space = true
}
func (p *jsPrinter) handleComma(t *jsToken) {
	p.comments(t, true)
	p.write(t)
	p.output.space = true
	if p.f.declarationStatement {
		if isExpression(p.f.parent.mode) {
			p.f.declarationAssignment = false
		}
		if p.f.declarationAssignment {
			p.f.declarationAssignment = false
			p.nl(false, true)
		}
	} else if p.f.mode == "ObjectLiteral" || p.f.mode == "Statement" && p.f.parent.mode == "ObjectLiteral" {
		if p.f.mode == "Statement" {
			p.restoreMode()
		}
		if !p.f.inlineFrame {
			p.nl()
		}
	}

}
func (p *jsPrinter) handleOperator(t *jsToken) {
	isGeneratorAsterisk := t.text == "*" && (reservedArray(p.f.last, []string{"function", "yield"}) || inArray(p.f.last.kind, []string{"START_BLOCK", "COMMA", "END_BLOCK", "SEMICOLON"}))
	isUnary := inArray(t.text, []string{"-", "+"}) && (inArray(p.f.last.kind, []string{"START_BLOCK", "START_EXPR", "EQUALS", "OPERATOR"}) || inArray(p.f.last.text, lineStarters) || p.f.last.text == ",")
	if !p.startOfStatement(t) {
		preserveStatementFlags := !isGeneratorAsterisk
		p.comments(t, preserveStatementFlags)
	}
	if t.text == "*" && p.f.last.kind == "DOT" {
		p.write(t)
		return
	}
	if t.text == "::" {
		p.write(t)
		return
	}
	if inArray(t.text, []string{"-", "+"}) && p.startOfObjectProperty() {
		p.write(t)
		return
	}
	if t.text == ":" && p.f.inCase {
		p.write(t)
		p.f.inCase = false
		p.f.caseBody = true
		if p.peek().kind != "START_BLOCK" {
			p.indent()
			p.nl()
			p.f.caseBlock = false
		} else {
			p.f.caseBlock = true
			p.output.space = true
		}
		return
	}
	spaceBefore := true
	spaceAfter := true
	if t.text == ":" {
		if p.f.ternaryDepth == 0 {
			spaceBefore = false
		} else {
			p.f.ternaryDepth -= 1
		}
	} else if t.text == "?" {
		p.f.ternaryDepth += 1
	}

	if isGeneratorAsterisk {
		spaceBefore = false
		nextToken := p.peek()
		spaceAfter = nextToken.kind != "EOF" && inArray(nextToken.kind, []string{"WORD", "RESERVED"})
	} else if t.text == "..." {
		spaceBefore = p.f.last.kind == "START_BLOCK"
		spaceAfter = false
	} else if inArray(t.text, []string{"--", "++", "!", "~"}) || isUnary {
		spaceBefore = false
		spaceAfter = false
		if t.newlines != 0 && (t.text == "--" || t.text == "++" || t.text == "~") {
			newLineNeeded := reservedArray(p.f.last, specialWords) && t.newlines != 0
			if newLineNeeded && (p.prev.ifBlock || p.prev.elseBlock) {
				p.restoreMode()
			}
			p.nl(newLineNeeded, true)
		}
		if p.f.last.text == ";" && isExpression(p.f.mode) {
			spaceBefore = true
		}
		if p.f.last.kind == "RESERVED" {
			spaceBefore = true
		} else if p.f.last.kind == "END_EXPR" {
			spaceBefore = !(p.f.last.text == "]" && (t.text == "--" || t.text == "++"))
		} else if p.f.last.kind == "OPERATOR" {
			spaceBefore = inArray(t.text, []string{"--", "-", "++", "+"}) && inArray(p.f.last.text, []string{"--", "-", "++", "+"})
			if inArray(t.text, []string{"+", "-"}) && inArray(p.f.last.text, []string{"--", "++"}) {
				spaceAfter = true
			}
		}

		if (p.f.mode == "BlockStatement" && !p.f.inlineFrame || p.f.mode == "Statement") && (p.f.last.text == "{" || p.f.last.text == ";") {
			p.nl()
		}
	}

	p.output.space = p.output.space || spaceBefore
	p.write(t)
	p.output.space = spaceAfter
}
func (p *jsPrinter) handleComment(t *jsToken, preserveStatementFlags bool) {
	if t.newlines != 0 {
		p.nl(false, preserveStatementFlags)
	} else {
		p.trim()
	}
	p.output.space = true
	p.write(t)
	p.nl(false, preserveStatementFlags)
}
func (p *jsPrinter) handleDot(t *jsToken) {
	if !p.startOfStatement(t) {
		p.comments(t, true)
	}
	if jsDigits.MatchString(p.f.last.text) {
		p.output.space = true
	}
	if reservedArray(p.f.last, specialWords) {
		p.output.space = false
	}
	p.write(t)
}
