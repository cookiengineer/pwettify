package python

import "strings"

type statementFormatter struct {
	buffer         strings.Builder
	lineHasContent bool
	previous       token
	beforePrevious token
}

func formatStatement(content string) string {

	current := &statementFormatter{}

	for _, item := range tokenize(content) {
		current.writeToken(item)
	}

	return strings.TrimRight(current.buffer.String(), " \t")

}

func (f *statementFormatter) writeToken(current token) {

	switch current.kind {

	case tokenComment:
		if f.lineHasContent {
			f.space()
		}
		f.write(current.text)

	case tokenWord, tokenNumber, tokenString:
		if f.needsSpaceBeforeValue() {
			f.space()
		}
		f.write(current.text)

	case tokenPunctuation:
		f.writePunctuation(current.text)

	case tokenOperator:
		f.writeOperator(current.text)

	}

	f.beforePrevious = f.previous
	f.previous = current

}

func (f *statementFormatter) writePunctuation(text string) {

	switch text {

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

	case ":", ".":

		f.write(text)

	case "@":

		if f.lineHasContent {
			f.space()
			f.write("@")
			f.space()
		} else {
			f.write("@")
		}

	default:

		f.write(text)

	}

}

func (f *statementFormatter) writeOperator(text string) {

	if isUnaryOperator(text, f.previous) {
		f.write(text)
		return
	}

	f.space()
	f.write(text)
	f.space()

}

func (f *statementFormatter) needsSpaceBeforeValue() bool {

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

func (f *statementFormatter) needsSpaceBeforeParen() bool {

	if f.lineHasContent == false {
		return false
	}

	if f.previous.kind == tokenWord {

		switch strings.ToLower(f.previous.text) {
		case "if", "elif", "else", "while", "for", "with", "return", "yield", "assert", "del", "raise", "except", "not", "and", "or", "in", "is", "lambda", "from", "import", "as", "match", "case", "await", "async":
			return true
		}

	}

	return false

}

func (f *statementFormatter) needsSpaceBeforeBrace() bool {

	if f.lineHasContent == false {
		return false
	}

	if f.previous.kind == tokenWord {

		switch strings.ToLower(f.previous.text) {
		case "if", "elif", "else", "while", "for", "with", "return", "yield", "assert", "del", "raise", "except", "not", "and", "or", "in", "is", "lambda", "from", "import", "as", "match", "case", "await", "async":
			return true
		}

	}

	return false

}

func (f *statementFormatter) write(value string) {
	f.buffer.WriteString(value)
	f.lineHasContent = true
}

func (f *statementFormatter) space() {

	if f.lineHasContent == false {
		return
	}

	output := f.buffer.String()

	if len(output) == 0 {
		return
	}

	last := output[len(output)-1]

	if last != ' ' && last != '\t' {
		f.buffer.WriteByte(' ')
	}

}

func isUnaryOperator(operator string, previous token) bool {

	if operator == "~" {
		return true
	}

	if operator != "-" && operator != "+" && operator != "*" && operator != "**" {
		return false
	}

	if previous.text == "" {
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
		case "return", "yield", "assert", "not", "and", "or", "in", "is", "lambda", "if", "elif", "while", "for", "raise", "del", "await":
			return true
		}

	}

	return false

}
