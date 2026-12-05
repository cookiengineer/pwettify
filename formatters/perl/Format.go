package perl

import "strings"

func Format(buffer []byte) ([]byte, error) {

	text := string(buffer)
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	lines := strings.Split(text, "\n")

	var result strings.Builder
	indent := 0
	inPOD := false
	heredoc := ""

	for _, raw := range lines {

		trimmed := strings.TrimSpace(raw)

		if inPOD {

			result.WriteString(raw)
			result.WriteByte('\n')

			if trimmed == "=cut" {
				inPOD = false
			}

			continue

		}

		if heredoc != "" {

			result.WriteString(raw)
			result.WriteByte('\n')

			if strings.TrimSpace(raw) == heredoc || strings.TrimSpace(raw) == heredoc+";" {
				heredoc = ""
			}

			continue

		}

		if strings.HasPrefix(raw, "=") && strings.HasPrefix(trimmed, "=cut") == false {
			result.WriteString(raw)
			result.WriteByte('\n')
			inPOD = true
			continue
		}

		if trimmed == "" {
			result.WriteByte('\n')
			continue
		}

		if name := perlHeredoc(trimmed); name != "" {
			heredoc = name
		}

		leadingCloses := 0

		for leadingCloses < len(trimmed) && trimmed[leadingCloses] == '}' {
			leadingCloses++
		}

		outputIndent := indent - leadingCloses

		if outputIndent < 0 {
			outputIndent = 0
		}

		writeIndent(&result, outputIndent)
		result.WriteString(trimmed)
		result.WriteByte('\n')

		opens, closes := countBraces(trimmed)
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

func countBraces(line string) (int, int) {

	opens := 0
	closes := 0
	quote := byte(0)
	comment := false

	for index := 0; index < len(line); index++ {

		current := line[index]

		if comment {
			break
		}

		if quote != 0 {

			if current == '\\' && index+1 < len(line) {
				index++
				continue
			}

			if current == quote {
				quote = 0
			}

			continue

		}

		if current == '#' {
			comment = true
			continue
		}

		if current == '\'' || current == '"' || current == '`' {
			quote = current
			continue
		}

		if current == '{' {
			opens++
		} else if current == '}' {
			closes++
		}

	}

	return opens, closes

}

func perlHeredoc(line string) string {

	index := strings.Index(line, "<<")

	if index < 0 {
		return ""
	}

	value := line[index+2:]

	if strings.HasPrefix(value, "~") {
		value = value[1:]
	}

	if value == "" {
		return ""
	}

	if value[0] == '\'' || value[0] == '"' {
		quote := value[0]
		value = value[1:]
		end := strings.IndexByte(value, quote)
		if end < 0 {
			return ""
		}
		return value[:end]
	}

	end := 0

	for end < len(value) && ((value[end] >= 'a' && value[end] <= 'z') || (value[end] >= 'A' && value[end] <= 'Z') || (value[end] >= '0' && value[end] <= '9') || value[end] == '_') {
		end++
	}

	if end == 0 {
		return ""
	}

	return value[:end]

}
