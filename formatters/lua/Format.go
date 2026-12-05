package lua

import "bytes"
import "strings"

type formatter struct {
	buffer          bytes.Buffer
	indent          int
	lineHasContent  bool
	previous        token
	beforePrevious  token
	parenDepth      int
	pendingFunction bool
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

	for _, item := range tokens {
		current.writeToken(item)
	}

	return current.finish(), nil

}

func (f *formatter) writeToken(current token) {

	switch current.kind {

	case tokenNewline:
		f.newline()

	case tokenComment:
		f.writeComment(current.text)

	case tokenString, tokenNumber:
		if f.needsSpaceBeforeValue() {
			f.space()
		}
		f.write(current.text)

	case tokenWord:
		f.writeWord(current.text)

	case tokenPunctuation:
		f.writePunctuation(current.text)

	case tokenOperator:
		f.writeOperator(current.text)

	}

	f.beforePrevious = f.previous
	f.previous = current

}

func (f *formatter) writeWord(text string) {

	switch strings.ToLower(text) {

	case "function":

		if f.needsSpaceBeforeValue() {
			f.space()
		}

		f.write(text)
		f.pendingFunction = true

	case "then", "do":

		if f.needsSpaceBeforeValue() {
			f.space()
		}

		f.write(text)
		f.newline()
		f.indent++

	case "repeat":

		if f.needsSpaceBeforeValue() {
			f.space()
		}

		f.write(text)
		f.newline()
		f.indent++

	case "end":

		if f.lineHasContent {
			f.newline()
		}

		if f.indent > 0 {
			f.indent--
		}

		f.write(text)
		f.newline()

	case "else":

		if f.lineHasContent {
			f.newline()
		}

		if f.indent > 0 {
			f.indent--
		}

		f.write(text)
		f.newline()
		f.indent++

	case "elseif":

		if f.lineHasContent {
			f.newline()
		}

		if f.indent > 0 {
			f.indent--
		}

		f.write(text)

	case "until":

		if f.lineHasContent {
			f.newline()
		}

		if f.indent > 0 {
			f.indent--
		}

		f.write(text)

	default:

		if f.needsSpaceBeforeValue() {
			f.space()
		}

		f.write(text)

	}

}

func (f *formatter) writePunctuation(text string) {

	switch text {

	case "(":

		if f.needsSpaceBeforeParen() {
			f.space()
		}

		f.write("(")
		f.parenDepth++

	case ")":

		f.write(")")

		if f.parenDepth > 0 {
			f.parenDepth--
		}

		if f.pendingFunction && f.parenDepth == 0 {
			f.newline()
			f.indent++
			f.pendingFunction = false
		}

	case "[":

		f.write("[")

	case "]":

		f.write("]")

	case "{":

		if f.needsSpaceBeforeBrace() {
			f.space()
		}

		f.write("{")

	case "}":

		f.write("}")

	case ",":

		f.write(",")
		f.space()

	case ";":

		f.write(";")
		f.newline()

	case ".", ":":

		f.write(text)

	default:

		f.write(text)

	}

}

func (f *formatter) writeOperator(text string) {

	if text == "..." || text == "::" {
		f.write(text)
		return
	}

	if isUnaryOperator(text, f.previous) {
		f.write(text)
		return
	}

	f.space()
	f.write(text)
	f.space()

}

func (f *formatter) writeComment(text string) {

	if strings.HasPrefix(text, "--") && strings.Contains(text, "\n") {

		if f.lineHasContent {
			f.space()
		}

		f.write(text)
		f.newline()

		return

	}

	if strings.HasPrefix(text, "--") {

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

func (f *formatter) needsSpaceBeforeValue() bool {

	if f.lineHasContent == false {
		return false
	}

	switch f.previous.kind {

	case tokenWord, tokenNumber, tokenString:
		return true

	case tokenOperator:
		return isUnaryOperator(f.previous.text, f.beforePrevious) == false

	case tokenPunctuation:
		switch f.previous.text {
		case ")", "]", "}", ",":
			return true
		}

	}

	return false

}

func (f *formatter) needsSpaceBeforeParen() bool {

	if f.lineHasContent == false {
		return false
	}

	if f.previous.kind == tokenWord {

		switch strings.ToLower(f.previous.text) {
		case "if", "elseif", "while", "for", "return", "and", "or", "not", "in", "local":
			return true
		}

	}

	return false

}

func (f *formatter) needsSpaceBeforeBrace() bool {

	if f.lineHasContent == false {
		return false
	}

	if f.previous.kind == tokenWord {

		switch strings.ToLower(f.previous.text) {
		case "return", "if", "elseif", "while", "for", "and", "or", "not", "in", "local", "then", "do", "else":
			return true
		}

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

	if operator == "#" || operator == "~" {
		return true
	}

	if operator != "-" {
		return false
	}

	if previous.text == "" || previous.kind == tokenNewline {
		return true
	}

	if previous.kind == tokenOperator {
		return true
	}

	if previous.kind == tokenPunctuation && (previous.text == "(" || previous.text == "[" || previous.text == "{" || previous.text == "," || previous.text == ":") {
		return true
	}

	if previous.kind == tokenWord {

		switch strings.ToLower(previous.text) {
		case "return", "and", "or", "not", "in", "if", "elseif", "while", "for", "then", "do", "else":
			return true
		}

	}

	return false

}
