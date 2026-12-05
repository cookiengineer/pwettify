package xml

import "strings"

type tokenKind int

const (
	tokenText tokenKind = iota
	tokenStart
	tokenEnd
	tokenSelf
	tokenComment
	tokenCDATA
	tokenInstruction
	tokenDeclaration
)

type token struct {
	kind tokenKind
	text string
}

func tokenize(input string) []token {

	tokens := make([]token, 0, len(input)/16)

	for index := 0; index < len(input); {

		if input[index] != '<' {

			start := index

			for index < len(input) && input[index] != '<' {
				index++
			}

			tokens = append(tokens, token{tokenText, input[start:index]})
			continue

		}

		if strings.HasPrefix(input[index:], "<!--") {

			end := strings.Index(input[index+4:], "-->")

			if end < 0 {
				tokens = append(tokens, token{tokenComment, input[index:]})
				break
			}

			end += index + 7
			tokens = append(tokens, token{tokenComment, input[index:end]})
			index = end
			continue

		}

		if strings.HasPrefix(input[index:], "<![CDATA[") {

			end := strings.Index(input[index+9:], "]]>")

			if end < 0 {
				tokens = append(tokens, token{tokenCDATA, input[index:]})
				break
			}

			end += index + 12
			tokens = append(tokens, token{tokenCDATA, input[index:end]})
			index = end
			continue

		}

		if strings.HasPrefix(input[index:], "<?") {

			end := strings.Index(input[index+2:], "?>")

			if end < 0 {
				tokens = append(tokens, token{tokenInstruction, input[index:]})
				break
			}

			end += index + 4
			tokens = append(tokens, token{tokenInstruction, input[index:end]})
			index = end
			continue

		}

		if strings.HasPrefix(input[index:], "<!") {

			end := scanDeclaration(input, index)
			tokens = append(tokens, token{tokenDeclaration, input[index:end]})
			index = end
			continue

		}

		end := scanTag(input, index)

		if strings.HasPrefix(input[index:], "</") {
			tokens = append(tokens, token{tokenEnd, input[index:end]})
		} else if end > index+1 && input[end-2] == '/' {
			tokens = append(tokens, token{tokenSelf, input[index:end]})
		} else {
			tokens = append(tokens, token{tokenStart, input[index:end]})
		}

		index = end

	}

	return tokens

}

func scanTag(input string, start int) int {

	quote := byte(0)

	for index := start + 1; index < len(input); index++ {

		current := input[index]

		if quote != 0 {

			if current == quote {
				quote = 0
			}

			continue

		}

		if current == '\'' || current == '"' {
			quote = current
			continue
		}

		if current == '>' {
			return index + 1
		}

	}

	return len(input)

}

func scanDeclaration(input string, start int) int {

	depth := 0
	quote := byte(0)

	for index := start; index < len(input); index++ {

		current := input[index]

		if quote != 0 {

			if current == quote {
				quote = 0
			}

			continue

		}

		if current == '\'' || current == '"' {
			quote = current
			continue
		}

		if current == '[' {
			depth++
		} else if current == ']' {
			if depth > 0 {
				depth--
			}
		} else if current == '>' && depth == 0 {
			return index + 1
		}

	}

	return len(input)

}

func tagName(tag string) string {

	tag = strings.TrimPrefix(tag, "<")
	tag = strings.TrimPrefix(tag, "/")

	end := 0

	for end < len(tag) {

		switch tag[end] {
		case ' ', '\t', '\r', '\n', '>', '/':
			return tag[:end]
		}

		end++

	}

	return tag

}

func isSimpleElement(tokens []token, index int) (int, bool) {

	if tokens[index].kind != tokenStart {
		return 0, false
	}

	name := tagName(tokens[index].text)

	if index+1 < len(tokens) && tokens[index+1].kind == tokenEnd {

		if tagName(tokens[index+1].text) == name {
			return 1, true
		}

	}

	if index+2 < len(tokens) && tokens[index+1].kind == tokenText && tokens[index+2].kind == tokenEnd {

		if tagName(tokens[index+2].text) == name {
			return 2, true
		}

	}

	return 0, false

}
