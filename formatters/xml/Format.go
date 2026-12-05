package xml

import "strings"

type formatter struct {
	buffer         strings.Builder
	indent         int
	lineHasContent bool
}

func Format(buffer []byte) ([]byte, error) {

	tokens := tokenize(string(buffer))

	current := &formatter{}

	for index := 0; index < len(tokens); index++ {

		item := tokens[index]

		switch item.kind {

		case tokenText:

			trimmed := strings.TrimSpace(item.text)

			if trimmed == "" {
				continue
			}

			current.write(trimmed)
			current.newline()

		case tokenComment, tokenCDATA, tokenInstruction, tokenDeclaration:

			current.write(item.text)
			current.newline()

		case tokenSelf:

			current.write(item.text)
			current.newline()

		case tokenStart:

			if skip, ok := isSimpleElement(tokens, index); ok {

				current.write(tokens[index].text)

				if skip == 2 {
					current.write(tokens[index+1].text)
				}

				current.write(tokens[index+skip].text)
				current.newline()
				index += skip
				continue

			}

			current.write(item.text)
			current.newline()
			current.indent++

		case tokenEnd:

			current.newline()

			if current.indent > 0 {
				current.indent--
			}

			current.write(item.text)
			current.newline()

		}

	}

	return current.finish(), nil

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

func (f *formatter) newline() {

	if f.lineHasContent == false {
		return
	}

	output := f.buffer.String()
	end := len(output)

	for end > 0 && (output[end-1] == ' ' || output[end-1] == '\t') {
		end--
	}

	if end != len(output) {
		f.buffer.Reset()
		f.buffer.WriteString(output[:end])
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
