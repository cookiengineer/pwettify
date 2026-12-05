package vbscript

import "strings"

func Format(buffer []byte) ([]byte, error) {

	text := string(buffer)
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	lines := strings.Split(text, "\n")

	var result strings.Builder
	indent := 0

	for index := 0; index < len(lines); index++ {

		line := strings.TrimSpace(lines[index])

		for strings.HasSuffix(line, "_") && index+1 < len(lines) {
			line = strings.TrimSpace(strings.TrimSuffix(line, "_"))
			index++
			line += " " + strings.TrimSpace(lines[index])
		}

		if line == "" {
			result.WriteByte('\n')
			continue
		}

		for _, statement := range splitStatements(line) {

			statement = strings.TrimSpace(statement)

			if statement == "" {
				continue
			}

			lower := strings.ToLower(statement)

			if isComment(lower) {
				writeIndent(&result, indent)
				result.WriteString(statement)
				result.WriteByte('\n')
				continue
			}

			if isLabel(statement) {
				result.WriteString(statement)
				result.WriteByte('\n')
				continue
			}

			if (isClosing(lower) || isMiddle(lower)) && indent > 0 {
				indent--
			}

			writeIndent(&result, indent)
			result.WriteString(statement)
			result.WriteByte('\n')

			if isMiddle(lower) {
				indent++
			}

			if isOpening(lower) {
				indent++
			}

		}

	}

	output := strings.TrimRight(result.String(), " \t\n")

	if output == "" {
		return []byte{}, nil
	}

	return []byte(output + "\n"), nil

}

func splitStatements(line string) []string {

	statements := make([]string, 0)
	var current strings.Builder
	inString := false

	for index := 0; index < len(line); index++ {

		char := line[index]

		if inString {

			current.WriteByte(char)

			if char == '"' {

				if index+1 < len(line) && line[index+1] == '"' {
					current.WriteByte('"')
					index++
				} else {
					inString = false
				}

			}

			continue

		}

		if char == '"' {
			inString = true
			current.WriteByte(char)
			continue
		}

		if char == '\'' {
			current.WriteString(line[index:])
			break
		}

		if char == ':' {

			segment := strings.TrimSpace(current.String())

			if isLabelName(segment) {
				statements = append(statements, segment+":")
				current.Reset()
				continue
			}

			statements = append(statements, segment)
			current.Reset()
			continue

		}

		current.WriteByte(char)

	}

	statements = append(statements, strings.TrimSpace(current.String()))

	return statements

}

func writeIndent(result *strings.Builder, indent int) {

	for index := 0; index < indent; index++ {
		result.WriteByte('\t')
	}

}

func isComment(lower string) bool {

	if strings.HasPrefix(lower, "'") {
		return true
	}

	if lower == "rem" || strings.HasPrefix(lower, "rem ") || strings.HasPrefix(lower, "rem\t") {
		return true
	}

	return false

}

func isLabel(statement string) bool {

	if strings.HasSuffix(statement, ":") == false {
		return false
	}

	return isLabelName(strings.TrimSuffix(statement, ":"))

}

func isLabelName(value string) bool {

	if value == "" {
		return false
	}

	for index := 0; index < len(value); index++ {

		char := value[index]

		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || char == '_' {
			continue
		}

		if index > 0 && char >= '0' && char <= '9' {
			continue
		}

		return false

	}

	return true

}

func isOpening(lower string) bool {

	if strings.HasPrefix(lower, "sub ") ||
		strings.HasPrefix(lower, "function ") ||
		strings.HasPrefix(lower, "property ") ||
		strings.HasPrefix(lower, "class ") ||
		strings.HasPrefix(lower, "type ") ||
		strings.HasPrefix(lower, "enum ") ||
		strings.HasPrefix(lower, "select case ") ||
		strings.HasPrefix(lower, "with ") ||
		strings.HasPrefix(lower, "for ") ||
		strings.HasPrefix(lower, "for each ") ||
		strings.HasPrefix(lower, "while ") {
		return true
	}

	if lower == "do" || strings.HasPrefix(lower, "do ") {
		return true
	}

	if strings.HasPrefix(lower, "if ") {

		position := strings.Index(lower, " then")

		if position >= 0 {
			rest := strings.TrimSpace(lower[position+5:])
			return rest == "" || strings.HasPrefix(rest, "'")
		}

	}

	return false

}

func isClosing(lower string) bool {

	switch lower {
	case "end if", "end sub", "end function", "end property", "end class", "end type", "end enum", "end select", "end with", "next", "loop", "wend":
		return true
	}

	if strings.HasPrefix(lower, "next ") || strings.HasPrefix(lower, "loop ") {
		return true
	}

	return false

}

func isMiddle(lower string) bool {

	if lower == "else" || strings.HasPrefix(lower, "else ") {
		return true
	}

	if strings.HasPrefix(lower, "elseif ") {
		return true
	}

	return false

}
