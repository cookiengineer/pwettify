package powershell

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

			for index < len(input) && (input[index] == ' ' || input[index] == '\t') {
				index++
			}

			tokens = append(tokens, token{tokenSpace, " "})

		case current == '#':

			start := index

			for index < len(input) && input[index] != '\n' && input[index] != '\r' {
				index++
			}

			tokens = append(tokens, token{tokenComment, string(input[start:index])})

		case current == '<' && index+1 < len(input) && input[index+1] == '#':

			start := index
			index += 2

			for index+1 < len(input) && !(input[index] == '#' && input[index+1] == '>') {
				index++
			}

			if index+1 < len(input) {
				index += 2
			} else {
				index = len(input)
			}

			tokens = append(tokens, token{tokenComment, string(input[start:index])})

		case current == '@' && index+1 < len(input) && (input[index+1] == '"' || input[index+1] == '\'') && isHereStringStart(input, index+2):

			end := scanHereString(input, index+2, input[index+1])
			tokens = append(tokens, token{tokenHereString, string(input[index:end])})
			index = end

		case current == '"':

			end, err := scanDoubleString(input, index)

			if err != nil {
				return nil, err
			}

			tokens = append(tokens, token{tokenString, string(input[index:end])})
			index = end

		case current == '\'':

			end, err := scanSingleString(input, index)

			if err != nil {
				return nil, err
			}

			tokens = append(tokens, token{tokenString, string(input[index:end])})
			index = end

		case current == '$':

			if index+1 < len(input) && input[index+1] == '(' {

				tokens = append(tokens, token{tokenPunctuation, "$("})
				index += 2
				continue

			}

			end := scanVariable(input, index)
			tokens = append(tokens, token{tokenVariable, string(input[index:end])})
			index = end

		case current == '@':

			if index+1 < len(input) && (input[index+1] == '(' || input[index+1] == '{') {

				tokens = append(tokens, token{tokenPunctuation, "@"})
				index++
				continue

			}

			if index+1 < len(input) && isWordStart(input[index+1]) {

				end := scanAtVariable(input, index)
				tokens = append(tokens, token{tokenVariable, string(input[index:end])})
				index = end
				continue

			}

			tokens = append(tokens, token{tokenOperator, "@"})
			index++

		case current == '-' && index+1 < len(input) && isLetter(input[index+1]):

			start := index

			for index < len(input) && isWordPart(input[index]) {
				index++
			}

			tokens = append(tokens, token{tokenWord, string(input[start:index])})

		case isWordStart(current):

			start := index

			for index < len(input) && isWordPart(input[index]) {
				index++
			}

			tokens = append(tokens, token{tokenWord, string(input[start:index])})

		case isDigit(current):

			if index+1 < len(input) && input[index+1] == '>' {

				end := index + 2

				if end < len(input) && input[end] == '>' {
					end++
				}

				tokens = append(tokens, token{tokenOperator, string(input[index:end])})
				index = end
				continue

			}

			start := index
			index = scanNumber(input, index)
			tokens = append(tokens, token{tokenNumber, string(input[start:index])})

		case current == '(' || current == ')' || current == '[' || current == ']' || current == '{' || current == '}' || current == ',' || current == ';' || current == '.' || current == ':':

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

func isHereStringStart(input []byte, start int) bool {

	if start >= len(input) {
		return false
	}

	return input[start] == '\r' || input[start] == '\n'

}

func scanHereString(input []byte, start int, quote byte) int {

	for index := start; index < len(input); index++ {

		if input[index] != '\n' {
			continue
		}

		lineStart := index + 1

		if lineStart+1 < len(input) && input[lineStart] == quote && input[lineStart+1] == '@' {
			return lineStart + 2
		}

	}

	return len(input)

}

func scanDoubleString(input []byte, start int) (int, error) {

	index := start + 1

	for index < len(input) {

		if input[index] == '`' {
			index += 2
			continue
		}

		if input[index] == '"' {

			if index+1 < len(input) && input[index+1] == '"' {
				index += 2
				continue
			}

			return index + 1, nil

		}

		index++

	}

	return len(input), nil

}

func scanSingleString(input []byte, start int) (int, error) {

	index := start + 1

	for index < len(input) {

		if input[index] == '\'' {

			if index+1 < len(input) && input[index+1] == '\'' {
				index += 2
				continue
			}

			return index + 1, nil

		}

		index++

	}

	return len(input), nil

}

func scanVariable(input []byte, start int) int {

	index := start + 1

	if index < len(input) && input[index] == '{' {

		for index < len(input) && input[index] != '}' {
			index++
		}

		if index < len(input) {
			index++
		}

		return index

	}

	for index < len(input) && isVariablePart(input[index]) {
		index++
	}

	if index == start+1 {
		return index
	}

	return index

}

func scanAtVariable(input []byte, start int) int {

	index := start + 1

	for index < len(input) && isWordPart(input[index]) {
		index++
	}

	return index

}

func scanNumber(input []byte, start int) int {

	index := start

	if index+1 < len(input) && input[index] == '0' && (input[index+1] == 'x' || input[index+1] == 'X') {

		index += 2

		for index < len(input) && isHex(input[index]) {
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

	for index < len(input) && isLetter(input[index]) {
		index++
	}

	return index

}

var operators = []string{
	"&&",
	"||",
	"::",
	"..",
	"++",
	"--",
	"+=",
	"-=",
	"*=",
	"/=",
	"%=",
	">>",
	">",
	"<",
	"=",
	"+",
	"-",
	"*",
	"/",
	"%",
	"!",
	"&",
	"|",
	"?",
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
	return isLetter(value) || value == '_' || value == '\\' || value == '/'
}

func isWordPart(value byte) bool {
	return isLetter(value) || isDigit(value) || value == '_' || value == '-' || value == ':' || value == '\\' || value == '/' || value == '.'
}

func isVariablePart(value byte) bool {
	return isLetter(value) || isDigit(value) || value == '_' || value == ':' || value == '?' || value == '$' || value == '^'
}
