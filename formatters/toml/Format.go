package toml

import "strings"

func Format(buffer []byte) ([]byte, error) {

	text := string(buffer)
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	lines := strings.Split(text, "\n")

	var result strings.Builder
	depth := 0
	multiline := ""

	for _, raw := range lines {

		trimmed := strings.TrimSpace(raw)

		if multiline != "" {

			result.WriteString(strings.TrimRight(raw, " \t"))
			result.WriteByte('\n')

			if strings.Count(raw, multiline)%2 == 1 {
				multiline = ""
			}

			continue

		}

		if trimmed == "" {
			result.WriteByte('\n')
			continue
		}

		if strings.HasPrefix(trimmed, "#") {
			result.WriteString(trimmed)
			result.WriteByte('\n')
			continue
		}

		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			result.WriteString(trimmed)
			result.WriteByte('\n')
			depth = 0
			continue
		}

		if depth > 0 {

			opens, closes := countBrackets(trimmed)
			indent := depth

			if strings.HasPrefix(trimmed, "]") || strings.HasPrefix(trimmed, "}") {
				indent--
			}

			writeIndent(&result, indent)
			result.WriteString(trimmed)
			result.WriteByte('\n')

			depth += opens - closes

			if depth < 0 {
				depth = 0
			}

			continue

		}

		key, value, ok := splitKeyValue(trimmed)

		if ok == false {
			result.WriteString(trimmed)
			result.WriteByte('\n')
			continue
		}

		value, comment := splitComment(value)

		result.WriteString(key + " = " + value)

		if comment != "" {
			result.WriteString(" " + comment)
		}

		result.WriteByte('\n')

		if strings.Count(value, `"""`)%2 == 1 {
			multiline = `"""`
		} else if strings.Count(value, `'''`)%2 == 1 {
			multiline = `'''`
		}

		opens, closes := countBrackets(value)
		depth = opens - closes

		if depth < 0 {
			depth = 0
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

func splitKeyValue(input string) (string, string, bool) {

	quote := byte(0)

	for index := 0; index < len(input); index++ {

		current := input[index]

		if quote != 0 {

			if current == '\\' && index+1 < len(input) {
				index++
				continue
			}

			if current == quote {
				quote = 0
			}

			continue

		}

		if current == '\'' || current == '"' {
			quote = current
			continue
		}

		if current == '=' {
			key := strings.TrimSpace(input[:index])
			value := strings.TrimSpace(input[index+1:])
			return key, value, key != ""
		}

	}

	return "", "", false

}

func splitComment(input string) (string, string) {

	quote := byte(0)

	for index := 0; index < len(input); index++ {

		current := input[index]

		if quote != 0 {

			if current == '\\' && index+1 < len(input) {
				index++
				continue
			}

			if current == quote {
				quote = 0
			}

			continue

		}

		if current == '\'' || current == '"' {
			quote = current
			continue
		}

		if current == '#' {
			return strings.TrimSpace(input[:index]), strings.TrimSpace(input[index:])
		}

	}

	return strings.TrimSpace(input), ""

}

func countBrackets(input string) (int, int) {

	opens := 0
	closes := 0
	quote := byte(0)

	for index := 0; index < len(input); index++ {

		current := input[index]

		if quote != 0 {

			if current == '\\' && index+1 < len(input) {
				index++
				continue
			}

			if current == quote {
				quote = 0
			}

			continue

		}

		if current == '\'' || current == '"' {
			quote = current
			continue
		}

		switch current {
		case '[', '{':
			opens++
		case ']', '}':
			closes++
		}

	}

	return opens, closes

}
