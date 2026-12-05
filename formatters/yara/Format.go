package yara

import "strings"

func Format(buffer []byte) ([]byte, error) {

	text := string(buffer)
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	lines := strings.Split(text, "\n")

	var result strings.Builder
	indent := 0
	section := false
	inComment := false

	for _, raw := range lines {

		trimmed := strings.TrimSpace(raw)

		if inComment {

			writeIndent(&result, indent)
			result.WriteString(trimmed)
			result.WriteByte('\n')

			if strings.Contains(trimmed, "*/") {
				inComment = false
			}

			continue

		}

		if trimmed == "" {
			result.WriteByte('\n')
			continue
		}

		if strings.HasPrefix(trimmed, "//") {
			writeIndent(&result, indent)
			result.WriteString(trimmed)
			result.WriteByte('\n')
			continue
		}

		if strings.HasPrefix(trimmed, "/*") {
			writeIndent(&result, indent)
			result.WriteString(trimmed)
			result.WriteByte('\n')

			if strings.Contains(trimmed, "*/") == false {
				inComment = true
			}

			continue
		}

		if strings.HasPrefix(trimmed, "}") {

			if section {
				indent--
				section = false
			}

			if indent > 0 {
				indent--
			}

			writeIndent(&result, indent)
			result.WriteString(trimmed)
			result.WriteByte('\n')
			continue

		}

		if trimmed == "meta:" || trimmed == "strings:" || trimmed == "condition:" {

			if section {
				indent--
			}

			writeIndent(&result, indent)
			result.WriteString(trimmed)
			result.WriteByte('\n')

			indent++
			section = true
			continue

		}

		writeIndent(&result, indent)
		result.WriteString(trimmed)
		result.WriteByte('\n')

		if strings.HasSuffix(trimmed, "{") {
			indent++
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
