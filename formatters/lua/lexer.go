package lua

import "bytes"

func tokenize(input []byte) ([]token, error) {

	tokens := make([]token, 0, len(input)/4)

	for index := 0; index < len(input); {

		current := input[index]

		switch {

		case current == '\r':

			if index+1 < len(input) && input[index+1] == '\n' {
				index += 2
			} else {
				index++
			}

			tokens = append(tokens, token{tokenNewline, "\n"})

		case current == '\n':

			tokens = append(tokens, token{tokenNewline, "\n"})
			index++

		case current == ' ' || current == '\t':

			index++

		case current == '-' && index+1 < len(input) && input[index+1] == '-':

			start := index
			index += 2

			if index < len(input) && input[index] == '[' {

				if level, ok := longBracketLevel(input, index); ok {
					index = scanLongBracket(input, index, level)
					tokens = append(tokens, token{tokenComment, string(input[start:index])})
					continue
				}

			}

			for index < len(input) && input[index] != '\n' && input[index] != '\r' {
				index++
			}

			tokens = append(tokens, token{tokenComment, string(input[start:index])})

		case current == '\'' || current == '"':

			end := scanString(input, index)
			tokens = append(tokens, token{tokenString, string(input[index:end])})
			index = end

		case current == '[':

			if level, ok := longBracketLevel(input, index); ok {
				end := scanLongBracket(input, index, level)
				tokens = append(tokens, token{tokenString, string(input[index:end])})
				index = end
				continue
			}

			tokens = append(tokens, token{tokenPunctuation, "["})
			index++

		case isWordStart(current):

			start := index

			for index < len(input) && isWordPart(input[index]) {
				index++
			}

			tokens = append(tokens, token{tokenWord, string(input[start:index])})

		case isDigit(current) || (current == '.' && index+1 < len(input) && isDigit(input[index+1])):

			start := index
			index = scanNumber(input, index)
			tokens = append(tokens, token{tokenNumber, string(input[start:index])})

		case (current == '.' && index+1 < len(input) && input[index+1] == '.') || (current == ':' && index+1 < len(input) && input[index+1] == ':'):

			end := scanOperator(input, index)
			tokens = append(tokens, token{tokenOperator, string(input[index:end])})
			index = end

		case current == '(' || current == ')' || current == ']' || current == '{' || current == '}' || current == ',' || current == ';' || current == '.' || current == ':':

			tokens = append(tokens, token{tokenPunctuation, string(current)})
			index++

		default:

			end := scanOperator(input, index)
			tokens = append(tokens, token{tokenOperator, string(input[index:end])})
			index = end

		}

	}

	return tokens, nil

}

func longBracketLevel(input []byte, start int) (int, bool) {

	index := start + 1
	level := 0

	for index < len(input) && input[index] == '=' {
		level++
		index++
	}

	if index < len(input) && input[index] == '[' {
		return level, true
	}

	return 0, false

}

func scanLongBracket(input []byte, start int, level int) int {

	closing := "]" + string(bytes.Repeat([]byte("="), level)) + "]"
	index := bytes.Index(input[start:], []byte(closing))

	if index < 0 {
		return len(input)
	}

	return start + index + len(closing)

}

func scanString(input []byte, start int) int {

	quote := input[start]
	index := start + 1

	for index < len(input) {

		if input[index] == '\\' && index+1 < len(input) {
			index += 2
			continue
		}

		if input[index] == quote {
			return index + 1
		}

		index++

	}

	return len(input)

}

func scanNumber(input []byte, start int) int {

	index := start

	if index+1 < len(input) && input[index] == '0' && (input[index+1] == 'x' || input[index+1] == 'X') {

		index += 2

		for index < len(input) && (isHex(input[index]) || input[index] == '.') {
			index++
		}

		return index

	}

	for index < len(input) && isDigit(input[index]) {
		index++
	}

	if index < len(input) && input[index] == '.' && (index+1 >= len(input) || input[index+1] != '.') {

		index++

		for index < len(input) && isDigit(input[index]) {
			index++
		}

	}

	if index < len(input) && (input[index] == 'e' || input[index] == 'E') {

		next := index + 1

		if next < len(input) && (input[next] == '+' || input[next] == '-') {
			next++
		}

		if next < len(input) && isDigit(input[next]) {

			index = next

			for index < len(input) && isDigit(input[index]) {
				index++
			}

		}

	}

	return index

}

var operators = []string{
	"...",
	"..",
	"==",
	"~=",
	"<=",
	">=",
	"//",
	"::",
	"<<",
	">>",
	"+",
	"-",
	"*",
	"/",
	"%",
	"^",
	"#",
	"&",
	"|",
	"~",
	"<",
	">",
	"=",
}

func scanOperator(input []byte, start int) int {

	for _, operator := range operators {
		if bytes.HasPrefix(input[start:], []byte(operator)) {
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
