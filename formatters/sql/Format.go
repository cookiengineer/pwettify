package sql

import "bytes"
import "strings"

type formatter struct {
	buffer         bytes.Buffer
	indent         int
	base           int
	parens         []bool
	bases          []int
	lineHasContent bool
	previous       token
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

	for index := 0; index < len(tokens); index++ {
		current.writeToken(tokens, index)
	}

	return current.finish(), nil

}

func (f *formatter) writeToken(tokens []token, index int) {

	current := tokens[index]
	upper := strings.ToUpper(current.text)
	previous := strings.ToUpper(f.previous.text)

	switch current.kind {

	case tokenComment:
		f.writeComment(current.text)

	case tokenPunctuation:
		f.writePunctuation(tokens, index, current)

	case tokenOperator:
		f.writeOperator(current)

	case tokenWord:
		f.writeWord(current, upper, previous)

	default:

		if f.needsSpace(current) && isStringPrefix(f.previous, current) == false {
			f.space()
		}

		f.write(current.text)

	}

	if current.kind != tokenComment {
		f.previous = current
	}

}

func (f *formatter) writeComment(text string) {

	if strings.HasPrefix(text, "/*") && strings.Contains(text, "\n") {

		if f.lineHasContent {
			f.space()
		}

		f.write(text)
		f.newline()

		return

	}

	if strings.HasPrefix(text, "/*") {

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

func (f *formatter) writePunctuation(tokens []token, index int, current token) {

	switch current.text {

	case "(":

		if f.needsSpaceBeforeParen() {
			f.space()
		}

		f.write("(")

		subquery := nextIsQuery(tokens, index)
		f.parens = append(f.parens, subquery)

		if subquery {
			f.bases = append(f.bases, f.base)
			f.indent++
			f.base = f.indent
			f.newline()
		}

	case ")":

		subquery := false

		if len(f.parens) > 0 {
			subquery = f.parens[len(f.parens)-1]
			f.parens = f.parens[:len(f.parens)-1]
		}

		if subquery {
			f.indent--
			f.base = f.bases[len(f.bases)-1]
			f.bases = f.bases[:len(f.bases)-1]
			f.newline()
		}

		f.write(")")

	case ",":

		f.write(",")
		f.space()

	case ";":

		f.write(";")
		f.newline()

		f.indent = 0
		f.base = 0

		if hasMore(tokens, index) {
			f.blankline()
		}

	case ".":

		f.write(".")

	default:

		f.write(current.text)

	}

}

func (f *formatter) writeOperator(current token) {

	switch current.text {
	case ".", "::", "->", "->>", "#>", "#>>":
		f.write(current.text)
		return
	}

	if isUnary(current.text, f.previous) {
		f.write(current.text)
		return
	}

	f.space()
	f.write(current.text)
	f.space()

}

func (f *formatter) writeWord(current token, upper string, previous string) {

	if isClause(upper, previous) {

		f.newline()
		f.indent = f.base
		f.write(upper)

		return

	}

	if upper == "AND" || upper == "OR" {

		if upper == "OR" && (previous == "CREATE" || previous == "ALTER" || previous == "DROP") {
			f.space()
			f.write(upper)
			return
		}

		f.newline()
		f.indent = f.base + 1
		f.write(upper)

		return

	}

	if f.needsSpace(current) {
		f.space()
	}

	if isKeyword(upper) {
		f.write(upper)
	} else {
		f.write(current.text)
	}

}

func (f *formatter) needsSpace(current token) bool {

	switch f.previous.kind {

	case tokenWord, tokenNumber, tokenString, tokenQuotedIdentifier, tokenParameter:
		return true

	case tokenPunctuation:
		return f.previous.text == ")" || f.previous.text == "," || f.previous.text == "]"

	}

	return false

}

func (f *formatter) needsSpaceBeforeParen() bool {

	if f.lineHasContent == false {
		return false
	}

	if f.previous.text == "." || f.previous.text == "::" || f.previous.text == "->" || f.previous.text == "->>" {
		return false
	}

	switch f.previous.kind {

	case tokenWord:
		return isKeyword(f.previous.text)

	case tokenPunctuation:
		return f.previous.text == ")" || f.previous.text == ","

	}

	return true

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

	f.trimRight()
	f.buffer.WriteByte('\n')
	f.lineHasContent = false

}

func (f *formatter) blankline() {

	if f.lineHasContent {
		f.newline()
	}

	data := f.buffer.Bytes()

	if len(data) > 0 && data[len(data)-1] == '\n' {
		f.buffer.WriteByte('\n')
	}

}

func (f *formatter) trimRight() {

	data := f.buffer.Bytes()
	end := len(data)

	for end > 0 && (data[end-1] == ' ' || data[end-1] == '\t') {
		end--
	}

	if end != len(data) {
		f.buffer.Truncate(end)
	}

}

func (f *formatter) finish() []byte {

	output := strings.TrimRight(f.buffer.String(), " \t\n")

	if output == "" {
		return []byte{}
	}

	return []byte(output + "\n")

}

func nextIsQuery(tokens []token, index int) bool {

	for current := index + 1; current < len(tokens); current++ {

		if tokens[current].kind == tokenComment {
			continue
		}

		if tokens[current].kind != tokenWord {
			return false
		}

		switch strings.ToUpper(tokens[current].text) {
		case "SELECT", "WITH", "VALUES", "INSERT", "UPDATE", "DELETE":
			return true
		}

		return false

	}

	return false

}

func hasMore(tokens []token, index int) bool {

	for current := index + 1; current < len(tokens); current++ {
		if tokens[current].kind != tokenComment {
			return true
		}
	}

	return false

}

func isStringPrefix(previous token, current token) bool {

	if current.kind != tokenString || previous.kind != tokenWord {
		return false
	}

	switch strings.ToUpper(previous.text) {
	case "E", "X", "N", "B":
		return true
	}

	return false

}

func isUnary(operator string, previous token) bool {

	if operator == "~" || operator == "!" {
		return true
	}

	if operator == "*" {

		if previous.kind == tokenPunctuation && (previous.text == "(" || previous.text == "," || previous.text == ".") {
			return true
		}

		return false

	}

	if operator != "-" && operator != "+" {
		return false
	}

	if previous.text == "" {
		return true
	}

	if previous.kind == tokenOperator {
		return true
	}

	if previous.kind == tokenPunctuation && (previous.text == "(" || previous.text == "," || previous.text == ".") {
		return true
	}

	if previous.kind == tokenWord && isExpressionStart(previous.text) {
		return true
	}

	return false

}
