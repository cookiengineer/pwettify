package ini

import "bytes"
import "strings"
import "unicode/utf8"

func Format(buffer []byte) ([]byte, error) {

	lines := parse(buffer)
	widths := maxKeyWidths(lines)

	var result bytes.Buffer

	for index, current := range lines {

		switch current.kind {

		case lineBlank:
			result.WriteByte('\n')

		case lineComment:
			result.WriteString(current.text)
			result.WriteByte('\n')

		case lineSection:
			result.WriteString("[" + current.section + "]")
			result.WriteByte('\n')

		case lineKeyValue:

			result.WriteString(current.key)

			padding := widths[index] - utf8.RuneCountInString(current.key)

			if padding > 0 {
				result.WriteString(strings.Repeat(" ", padding))
			}

			result.WriteString(" " + current.separator + " " + current.value)

			if current.hasInlineComment {
				result.WriteString(" " + current.inlineComment)
			}

			result.WriteByte('\n')

		case lineBare:
			result.WriteString(current.text)
			result.WriteByte('\n')

		case lineContinuation:
			result.WriteString("\t" + current.text)
			result.WriteByte('\n')

		}

	}

	output := strings.TrimRight(result.String(), " \t\n")

	if output == "" {
		return []byte{}, nil
	}

	return []byte(output + "\n"), nil

}

func maxKeyWidths(lines []line) []int {

	widths := make([]int, len(lines))

	current := 0
	start := 0

	flush := func(end int) {

		for index := start; index < end; index++ {
			if lines[index].kind == lineKeyValue {
				widths[index] = current
			}
		}

	}

	for index, currentLine := range lines {

		if currentLine.kind == lineSection {
			flush(index)
			start = index + 1
			current = 0
			continue
		}

		if currentLine.kind == lineKeyValue {
			width := utf8.RuneCountInString(currentLine.key)
			if width > current {
				current = width
			}
		}

	}

	flush(len(lines))

	return widths

}
