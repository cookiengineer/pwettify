package python

import "strings"

func Format(buffer []byte) ([]byte, error) {

	text := string(buffer)
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	lines := strings.Split(text, "\n")
	unit := indentUnit(lines)

	var result strings.Builder
	triple := ""

	for index := 0; index < len(lines); index++ {

		raw := strings.TrimRight(lines[index], " \t")

		if triple != "" {

			result.WriteString(raw)
			result.WriteByte('\n')

			if strings.Contains(raw, triple) {
				triple = ""
			}

			continue

		}

		trimmed := strings.TrimSpace(raw)

		if trimmed == "" {
			result.WriteByte('\n')
			continue
		}

		if strings.Count(raw, `"""`)%2 == 1 {
			result.WriteString(normalizeLine(raw, unit))
			result.WriteByte('\n')
			triple = `"""`
			continue
		}

		if strings.Count(raw, `'''`)%2 == 1 {
			result.WriteString(normalizeLine(raw, unit))
			result.WriteByte('\n')
			triple = `'''`
			continue
		}

		if strings.HasSuffix(trimmed, `\`) {
			result.WriteString(normalizeLine(raw, unit))
			result.WriteByte('\n')
			continue
		}

		prefix := normalizeIndent(raw, unit)
		content := strings.TrimSpace(raw)

		for _, statement := range splitStatements(content) {

			statement = strings.TrimSpace(statement)

			if statement == "" {
				continue
			}

			result.WriteString(prefix)
			result.WriteString(formatStatement(statement))
			result.WriteByte('\n')

		}

	}

	output := strings.TrimRight(result.String(), " \t\n")

	if output == "" {
		return []byte{}, nil
	}

	return []byte(output + "\n"), nil

}

func indentUnit(lines []string) int {

	unit := 0

	for _, line := range lines {

		if strings.TrimSpace(line) == "" {
			continue
		}

		spaces := 0

		for spaces < len(line) && line[spaces] == ' ' {
			spaces++
		}

		if spaces > 0 && (unit == 0 || spaces < unit) {
			unit = spaces
		}

	}

	if unit == 0 || unit > 8 {
		return 4
	}

	return unit

}

func normalizeIndent(line string, unit int) string {

	spaces := 0
	tabs := 0

	for spaces+tabs < len(line) {

		if line[spaces+tabs] == ' ' {
			spaces++
			continue
		}

		if line[spaces+tabs] == '\t' {
			tabs++
			continue
		}

		break

	}

	if tabs > 0 {
		return line[:spaces+tabs]
	}

	return strings.Repeat("\t", spaces/unit) + strings.Repeat(" ", spaces%unit)

}

func normalizeLine(line string, unit int) string {
	return normalizeIndent(line, unit) + strings.TrimLeft(line, " \t")
}

func splitStatements(content string) []string {

	statements := make([]string, 0)
	var current strings.Builder
	quote := byte(0)
	triple := false

	for index := 0; index < len(content); index++ {

		char := content[index]

		if quote != 0 {

			current.WriteByte(char)

			if triple {

				if char == quote && index+2 < len(content) && content[index+1] == quote && content[index+2] == quote {
					current.WriteByte(quote)
					current.WriteByte(quote)
					index += 2
					quote = 0
					triple = false
				}

				continue

			}

			if char == '\\' && index+1 < len(content) {
				current.WriteByte(content[index+1])
				index++
				continue
			}

			if char == quote {
				quote = 0
			}

			continue

		}

		if char == '\'' || char == '"' {

			quote = char
			current.WriteByte(char)

			if index+2 < len(content) && content[index+1] == char && content[index+2] == char {
				current.WriteByte(char)
				current.WriteByte(char)
				index += 2
				triple = true
			}

			continue

		}

		if char == '#' {
			current.WriteString(content[index:])
			break
		}

		if char == ';' {
			statements = append(statements, current.String())
			current.Reset()
			continue
		}

		current.WriteByte(char)

	}

	statements = append(statements, current.String())

	return statements

}
