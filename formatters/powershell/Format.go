package powershell

import "bytes"
import "strings"

type formatter struct {
	buffer         bytes.Buffer
	indent         int
	lineHasContent bool
	pendingSpace   bool
	previous       token
	beforePrevious token
}

func Format(buffer []byte) ([]byte, error) {

	tokens, err := tokenize(buffer)

	if err != nil {
		return nil, err
	}

	if len(tokens) == 0 {
		return buffer, nil
	}

	current := &formatter{}

	for index := range tokens {
		current.writeToken(tokens[index])
	}

	return current.finish(), nil

}

func (f *formatter) writeToken(current token) {

	if current.kind == tokenSpace {
		if f.lineHasContent {
			f.pendingSpace = true
		}
		return
	}

	switch current.kind {

	case tokenNewline:
		f.pendingSpace = false
		f.newline()

	case tokenComment:
		f.pendingSpace = false
		f.writeComment(current.text)

	case tokenHereString:
		f.pendingSpace = false
		if f.lineHasContent {
			f.space()
		}
		f.write(current.text)
		f.newline()

	case tokenWord, tokenVariable, tokenNumber, tokenString:
		if f.pendingSpace {
			f.space()
			f.pendingSpace = false
		}
		if f.needsSpaceBeforeValue() {
			f.space()
		}
		f.write(current.text)

	case tokenPunctuation:
		f.writePunctuation(current.text)

	case tokenOperator:
		f.pendingSpace = false
		f.writeOperator(current.text)

	}

	f.beforePrevious = f.previous
	f.previous = current

}

func (f *formatter) writeComment(text string) {

	if strings.HasPrefix(text, "<#") && strings.Contains(text, "\n") {

		if f.lineHasContent {
			f.space()
		}

		f.write(text)
		f.newline()

		return

	}

	if strings.HasPrefix(text, "<#") {

		if f.lineHasContent {
			f.space()
		}

		f.write(text)
		f.space()

		return

	}

	if f.lineHasContent {
		f.space()
	}

	f.write(text)
	f.newline()

}

func (f *formatter) writePunctuation(text string) {

	if f.pendingSpace {

		switch text {
		case "(", "[", "@", "$(", ".", ":":
			f.space()
		}

		f.pendingSpace = false

	}

	switch text {

	case "{":

		if f.lineHasContent && f.previous.text != "@" {
			f.space()
		}

		f.write("{")
		f.newline()
		f.indent++

	case "}":

		if f.lineHasContent {
			f.newline()
		}

		if f.indent > 0 {
			f.indent--
		}

		f.write("}")
		f.newline()

	case "(":

		if f.needsSpaceBeforeParen() {
			f.space()
		}

		f.write("(")

	case ")":

		f.write(")")

	case "[":

		f.write("[")

	case "]":

		f.write("]")

	case ",":

		f.write(",")
		f.space()

	case ";":

		f.write(";")
		f.newline()

	case "@":

		if f.needsSpaceBeforeAt() {
			f.space()
		}

		f.write("@")

	case ".", ":", "$(":

		f.write(text)

	default:

		f.write(text)

	}

}

func (f *formatter) writeOperator(text string) {

	switch text {

	case "::", "..":

		f.write(text)

	case "!", "++", "--":

		f.write(text)

	case "-", "+":

		if isUnaryOperator(text, f.beforePrevious) {
			f.write(text)
			return
		}

		f.space()
		f.write(text)
		f.space()

	default:

		f.space()
		f.write(text)
		f.space()

	}

}

func (f *formatter) needsSpaceBeforeValue() bool {

	if f.lineHasContent == false {
		return false
	}

	if f.previous.text == "::" || f.previous.text == ".." {
		return false
	}

	switch f.previous.kind {

	case tokenWord, tokenVariable, tokenNumber, tokenString:
		return true

	case tokenOperator:
		return isUnaryOperator(f.previous.text, f.beforePrevious) == false

	case tokenPunctuation:
		return f.previous.text == ")" || f.previous.text == "]"

	}

	return false

}

func (f *formatter) needsSpaceBeforeParen() bool {

	if f.lineHasContent == false {
		return false
	}

	if f.previous.text == "@" || f.previous.text == "$(" {
		return false
	}

	if f.previous.kind == tokenWord {

		switch strings.ToLower(f.previous.text) {
		case "if", "elseif", "for", "foreach", "while", "switch", "catch", "trap", "function", "filter", "workflow", "return", "throw", "using", "class", "enum", "do", "until":
			return true
		}

		return false

	}

	return f.previous.text == ")" || f.previous.text == "]"

}

func (f *formatter) needsSpaceBeforeAt() bool {

	if f.lineHasContent == false {
		return false
	}

	switch f.previous.kind {
	case tokenWord, tokenVariable, tokenNumber, tokenString:
		return true
	case tokenPunctuation:
		return f.previous.text == ")" || f.previous.text == "]"
	}

	return false

}

func (f *formatter) write(value string) {

	if f.lineHasContent == false {

		for index := 0; index < f.indent; index++ {
			f.buffer.WriteByte('\t')
		}

		f.lineHasContent = true

	}

	f.buffer.WriteString(value)

}

func (f *formatter) space() {

	if f.lineHasContent == false {
		return
	}

	data := f.buffer.Bytes()

	if len(data) == 0 {
		return
	}

	last := data[len(data)-1]

	if last != ' ' && last != '\t' && last != '\n' {
		f.buffer.WriteByte(' ')
	}

}

func (f *formatter) newline() {

	if f.lineHasContent == false {
		return
	}

	data := f.buffer.Bytes()
	end := len(data)

	for end > 0 && (data[end-1] == ' ' || data[end-1] == '\t') {
		end--
	}

	if end != len(data) {
		f.buffer.Truncate(end)
	}

	f.buffer.WriteByte('\n')
	f.lineHasContent = false

}

func (f *formatter) finish() []byte {

	output := strings.TrimRight(f.buffer.String(), " \t\n")

	if output == "" {
		return []byte{}
	}

	return []byte(output + "\n")

}

func isUnaryOperator(operator string, previous token) bool {

	if operator == "!" || operator == "++" || operator == "--" {
		return true
	}

	if operator != "-" && operator != "+" {
		return false
	}

	if previous.text == "" || previous.kind == tokenNewline {
		return true
	}

	if previous.kind == tokenOperator {
		return true
	}

	if previous.kind == tokenPunctuation && (previous.text == "(" || previous.text == "[" || previous.text == "," || previous.text == ";") {
		return true
	}

	if previous.kind == tokenWord {

		switch strings.ToLower(previous.text) {
		case "return", "throw", "-not", "-and", "-or", "-eq", "-ne", "-gt", "-lt", "-ge", "-le", "-like", "-match", "-contains", "-in", "-replace", "-split", "-join", "-is", "-as":
			return true
		}

	}

	return false

}
