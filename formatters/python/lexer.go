package python

type tokenKind int

const (
	tokenWord tokenKind = iota
	tokenNumber
	tokenString
	tokenComment
	tokenOperator
	tokenPunctuation
)

type token struct {
	kind tokenKind
	text string
}

func tokenize(content string) []token {

	tokens := make([]token, 0, len(content)/3)

	for index := 0; index < len(content); {

		current := content[index]

		if current == ' ' || current == '\t' {
			index++
			continue
		}

		if current == '#' {
			tokens = append(tokens, token{tokenComment, content[index:]})
			break
		}

		if current == '\'' || current == '"' {
			end := scanString(content, index)
			tokens = append(tokens, token{tokenString, content[index:end]})
			index = end
			continue
		}

		if isWordStart(current) {

			start := index

			for index < len(content) && isWordPart(content[index]) {
				index++
			}

			word := content[start:index]

			if index < len(content) && (content[index] == '\'' || content[index] == '"') && isStringPrefix(word) {
				end := scanString(content, index)
				tokens = append(tokens, token{tokenString, content[start:end]})
				index = end
				continue
			}

			tokens = append(tokens, token{tokenWord, word})
			continue

		}

		if isDigit(current) || (current == '.' && index+1 < len(content) && isDigit(content[index+1])) {
			start := index
			index = scanNumber(content, index)
			tokens = append(tokens, token{tokenNumber, content[start:index]})
			continue
		}

		if current == '(' || current == ')' || current == '[' || current == ']' || current == '{' || current == '}' || current == ',' || current == ':' || current == '.' || current == '@' {
			tokens = append(tokens, token{tokenPunctuation, string(current)})
			index++
			continue
		}

		end := scanOperator(content, index)
		tokens = append(tokens, token{tokenOperator, content[index:end]})
		index = end

	}

	return tokens

}

func scanString(content string, start int) int {

	quote := content[start]

	if start+2 < len(content) && content[start+1] == quote && content[start+2] == quote {

		index := start + 3

		for index+2 < len(content) {
			if content[index] == quote && content[index+1] == quote && content[index+2] == quote {
				return index + 3
			}
			index++
		}

		return len(content)

	}

	index := start + 1

	for index < len(content) {

		if content[index] == '\\' && index+1 < len(content) {
			index += 2
			continue
		}

		if content[index] == quote {
			return index + 1
		}

		index++

	}

	return len(content)

}

func scanNumber(content string, start int) int {

	index := start

	if index+1 < len(content) && content[index] == '0' && (content[index+1] == 'x' || content[index+1] == 'X' || content[index+1] == 'b' || content[index+1] == 'B' || content[index+1] == 'o' || content[index+1] == 'O') {

		index += 2

		for index < len(content) && (isHex(content[index]) || isLetter(content[index]) || content[index] == '_') {
			index++
		}

		return index

	}

	for index < len(content) && (isDigit(content[index]) || content[index] == '_') {
		index++
	}

	if index < len(content) && content[index] == '.' && (index+1 >= len(content) || content[index+1] != '.') {

		index++

		for index < len(content) && (isDigit(content[index]) || content[index] == '_') {
			index++
		}

	}

	if index < len(content) && (content[index] == 'e' || content[index] == 'E') {

		next := index + 1

		if next < len(content) && (content[next] == '+' || content[next] == '-') {
			next++
		}

		if next < len(content) && isDigit(content[next]) {

			index = next

			for index < len(content) && (isDigit(content[index]) || content[index] == '_') {
				index++
			}

		}

	}

	for index < len(content) && (isLetter(content[index]) || content[index] == '_') {
		index++
	}

	return index

}

var operators = []string{
	"**=",
	"//=",
	">>=",
	"<<=",
	"==",
	"!=",
	"<=",
	">=",
	":=",
	"->",
	"+=",
	"-=",
	"*=",
	"/=",
	"%=",
	"&=",
	"|=",
	"^=",
	"**",
	"//",
	"<<",
	">>",
	"<>",
	"=",
	"+",
	"-",
	"*",
	"/",
	"%",
	"&",
	"|",
	"^",
	"~",
	">",
	"<",
	"!",
}

func scanOperator(content string, start int) int {

	for _, operator := range operators {
		if len(content[start:]) >= len(operator) && content[start:start+len(operator)] == operator {
			return start + len(operator)
		}
	}

	return start + 1

}

func isLetter(value byte) bool {
	return (value >= 'a' && value <= 'z') || (value >= 'A' && value <= 'Z')
}

func isDigit(value byte) bool {
	return value >= '0' && value <= '9'
}

func isHex(value byte) bool {
	return isDigit(value) || (value >= 'a' && value <= 'f') || (value >= 'A' && value <= 'F')
}

func isWordStart(value byte) bool {
	return isLetter(value) || value == '_' || value >= 0x80
}

func isWordPart(value byte) bool {
	return isWordStart(value) || isDigit(value)
}

func isStringPrefix(word string) bool {

	switch word {
	case "r", "R", "b", "B", "u", "U", "f", "F", "br", "Br", "bR", "BR", "rb", "rB", "Rb", "RB", "fr", "Fr", "fR", "FR", "rf", "rF", "Rf", "RF":
		return true
	}

	return false

}
