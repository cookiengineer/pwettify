package sql

import "bytes"
import "fmt"

func tokenize(input []byte) ([]token, error) {

	tokens := make([]token, 0, len(input)/4)

	for i := 0; i < len(input); {

		current := input[i]

		switch {

		case isSpace(current):

			i++

		case current == '-' && i+1 < len(input) && input[i+1] == '-':

			start := i

			for i < len(input) && input[i] != '\n' {
				i++
			}

			tokens = append(tokens, token{tokenComment, string(input[start:i])})

		case current == '#' && i+1 < len(input) && (input[i+1] == '>' || input[i+1] == '-'):

			end := scanOperator(input, i)
			tokens = append(tokens, token{tokenOperator, string(input[i:end])})
			i = end

		case current == '#':

			start := i

			for i < len(input) && input[i] != '\n' {
				i++
			}

			tokens = append(tokens, token{tokenComment, string(input[start:i])})

		case current == '/' && i+1 < len(input) && input[i+1] == '*':

			end, err := scanBlockComment(input, i)

			if err != nil {
				return nil, err
			}

			tokens = append(tokens, token{tokenComment, string(input[i:end])})
			i = end

		case current == '\'':

			end, err := scanQuoted(input, i, '\'')

			if err != nil {
				return nil, err
			}

			tokens = append(tokens, token{tokenString, string(input[i:end])})
			i = end

		case current == '"':

			end, err := scanQuoted(input, i, '"')

			if err != nil {
				return nil, err
			}

			tokens = append(tokens, token{tokenQuotedIdentifier, string(input[i:end])})
			i = end

		case current == '`':

			end, err := scanQuoted(input, i, '`')

			if err != nil {
				return nil, err
			}

			tokens = append(tokens, token{tokenQuotedIdentifier, string(input[i:end])})
			i = end

		case current == '[':

			end, err := scanBracketIdentifier(input, i)

			if err != nil {
				return nil, err
			}

			tokens = append(tokens, token{tokenQuotedIdentifier, string(input[i:end])})
			i = end

		case current == '$':

			if end, ok := scanDollarQuoted(input, i); ok {
				tokens = append(tokens, token{tokenString, string(input[i:end])})
				i = end
			} else {
				end := scanParameter(input, i)
				tokens = append(tokens, token{tokenParameter, string(input[i:end])})
				i = end
			}

		case current == '?':

			tokens = append(tokens, token{tokenParameter, "?"})
			i++

		case current == ':':

			if i+1 < len(input) && input[i+1] == ':' {
				tokens = append(tokens, token{tokenOperator, "::"})
				i += 2
			} else if i+1 < len(input) && input[i+1] == '=' {
				tokens = append(tokens, token{tokenOperator, ":="})
				i += 2
			} else if i+1 < len(input) && isWordStart(input[i+1]) {
				end := scanParameter(input, i)
				tokens = append(tokens, token{tokenParameter, string(input[i:end])})
				i = end
			} else {
				tokens = append(tokens, token{tokenPunctuation, ":"})
				i++
			}

		case current == '@':

			end := scanParameter(input, i)
			tokens = append(tokens, token{tokenParameter, string(input[i:end])})
			i = end

		case isDigit(current) || (current == '.' && i+1 < len(input) && isDigit(input[i+1])):

			start := i
			i = scanNumber(input, i)
			tokens = append(tokens, token{tokenNumber, string(input[start:i])})

		case isWordStart(current):

			start := i

			for i < len(input) && isWordPart(input[i]) {
				i++
			}

			tokens = append(tokens, token{tokenWord, string(input[start:i])})

		case current == '(' || current == ')' || current == ',' || current == ';' || current == '.' || current == '{' || current == '}':

			tokens = append(tokens, token{tokenPunctuation, string(current)})
			i++

		default:

			end := scanOperator(input, i)
			tokens = append(tokens, token{tokenOperator, string(input[i:end])})
			i = end

		}

	}

	return tokens, nil

}

func scanQuoted(input []byte, start int, quote byte) (int, error) {

	i := start + 1

	for i < len(input) {

		if input[i] == '\\' && i+1 < len(input) {
			i += 2
			continue
		}

		if input[i] == quote {

			if i+1 < len(input) && input[i+1] == quote {
				i += 2
				continue
			}

			return i + 1, nil

		}

		i++

	}

	return 0, fmt.Errorf("unterminated quoted value")

}

func scanBracketIdentifier(input []byte, start int) (int, error) {

	i := start + 1

	for i < len(input) {

		if input[i] == ']' {

			if i+1 < len(input) && input[i+1] == ']' {
				i += 2
				continue
			}

			return i + 1, nil

		}

		i++

	}

	return 0, fmt.Errorf("unterminated bracket identifier")

}

func scanBlockComment(input []byte, start int) (int, error) {

	i := start + 2
	depth := 1

	for i < len(input) {

		if i+1 < len(input) && input[i] == '/' && input[i+1] == '*' {
			depth++
			i += 2
			continue
		}

		if i+1 < len(input) && input[i] == '*' && input[i+1] == '/' {
			depth--
			i += 2
			if depth == 0 {
				return i, nil
			}
			continue
		}

		i++

	}

	return 0, fmt.Errorf("unterminated block comment")

}

func scanDollarQuoted(input []byte, start int) (int, bool) {

	i := start + 1

	for i < len(input) && (isWordPart(input[i]) || input[i] == '$') {

		if input[i] == '$' {

			tag := input[start : i+1]
			index := bytes.Index(input[i+1:], tag)

			if index < 0 {
				return 0, false
			}

			return i + 1 + index + len(tag), true

		}

		i++

	}

	return 0, false

}

func scanParameter(input []byte, start int) int {

	i := start

	if input[i] == '@' {
		i++
		if i < len(input) && input[i] == '@' {
			i++
		}
	}

	if i < len(input) && (input[i] == '$' || input[i] == ':') {
		i++
	}

	for i < len(input) && isWordPart(input[i]) {
		i++
	}

	return i

}

func scanNumber(input []byte, start int) int {

	i := start

	if input[i] == '0' && i+1 < len(input) && (input[i+1] == 'x' || input[i+1] == 'X') {

		i += 2

		for i < len(input) && isHex(input[i]) {
			i++
		}

		return i

	}

	for i < len(input) && isDigit(input[i]) {
		i++
	}

	if i < len(input) && input[i] == '.' {

		i++

		for i < len(input) && isDigit(input[i]) {
			i++
		}

	}

	if i < len(input) && (input[i] == 'e' || input[i] == 'E') {

		next := i + 1

		if next < len(input) && (input[next] == '+' || input[next] == '-') {
			next++
		}

		if next < len(input) && isDigit(input[next]) {

			i = next

			for i < len(input) && isDigit(input[i]) {
				i++
			}

		}

	}

	return i

}

var operators = []string{
	"->>",
	"#>>",
	"!~*",
	"||/",
	"::",
	"->",
	"#>",
	">=",
	"<=",
	"<>",
	"!=",
	"||",
	"&&",
	":=",
	"=>",
	"!~",
	"~*",
	"@>",
	"<@",
	"?|",
	"?&",
	"|/",
	"<<",
	">>",
	"**",
	"..",
}

func scanOperator(input []byte, start int) int {

	for _, operator := range operators {
		if bytes.HasPrefix(input[start:], []byte(operator)) {
			return start + len(operator)
		}
	}

	return start + 1

}

func isSpace(value byte) bool {
	return value == ' ' || value == '\t' || value == '\r' || value == '\n'
}

func isDigit(value byte) bool {
	return value >= '0' && value <= '9'
}

func isHex(value byte) bool {
	return isDigit(value) || (value >= 'a' && value <= 'f') || (value >= 'A' && value <= 'F')
}

func isWordStart(value byte) bool {
	return (value >= 'a' && value <= 'z') || (value >= 'A' && value <= 'Z') || value == '_' || value >= 0x80
}

func isWordPart(value byte) bool {
	return isWordStart(value) || isDigit(value) || value == '$'
}
