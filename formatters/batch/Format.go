package batch

import "strings"

func Format(buffer []byte) ([]byte, error) {

	text := string(buffer)
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	lines := strings.Split(text, "\n")

	var result strings.Builder
	indent := 0

	for _, raw := range lines {

		line := strings.TrimSpace(raw)

		if line == "" {
			result.WriteByte('\n')
			continue
		}

		lower := strings.ToLower(line)

		if isLabel(line) {
			result.WriteString(line)
			result.WriteByte('\n')
			continue
		}

		if isComment(lower) {
			writeIndent(&result, indent)
			result.WriteString(line)
			result.WriteByte('\n')
			continue
		}

		leadingCloses := 0

		for leadingCloses < len(line) && line[leadingCloses] == ')' {
			leadingCloses++
		}

		outputIndent := indent - leadingCloses

		if outputIndent < 0 {
			outputIndent = 0
		}

		writeIndent(&result, outputIndent)
		result.WriteString(line)
		result.WriteByte('\n')

		opens, closes := countParens(line)
		indent = outputIndent + opens - (closes - leadingCloses)

		if indent < 0 {
			indent = 0
		}

	}

	output := strings.TrimRight(result.String(), " \t\n")

	if output == "" {
		return []byte{}, nil
	}

	return []byte(output + "\n"), nil

}

func writeIndent(result *strings.Builder, indent int) {

	for index := 0; index < indent; index++ {
		result.WriteByte('\t')
	}

}

func isLabel(line string) bool {
	return strings.HasPrefix(line, ":") && strings.HasPrefix(line, "::") == false
}

func isComment(lower string) bool {

	trimmed := strings.TrimPrefix(lower, "@")

	if trimmed == "rem" || strings.HasPrefix(trimmed, "rem ") || strings.HasPrefix(trimmed, "rem\t") {
		return true
	}

	return strings.HasPrefix(trimmed, "::")

}

func countParens(line string) (int, int) {

	opens := 0
	closes := 0
	inString := false

	for index := 0; index < len(line); index++ {

		char := line[index]

		if char == '"' {
			inString = !inString
			continue
		}

		if inString {
			continue
		}

		if char == '(' {
			opens++
		} else if char == ')' {
			closes++
		}

	}

	return opens, closes

}
