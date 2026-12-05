package php

import "strings"

func hasComments(buffer []byte) bool {

	quote := byte(0)

	for index := 0; index < len(buffer); index++ {

		current := buffer[index]

		if quote != 0 {

			if current == '\\' && index+1 < len(buffer) {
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

		if current == '/' && index+1 < len(buffer) && buffer[index+1] == '/' {
			return true
		}

		if current == '#' && (index+1 >= len(buffer) || buffer[index+1] != '[') {
			return true
		}

		if current == '/' && index+1 < len(buffer) && buffer[index+1] == '*' {
			return true
		}

	}

	return false

}

func formatPreservingComments(buffer []byte) string {

	text := string(buffer)
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	lines := strings.Split(text, "\n")

	var result strings.Builder
	indent := 0
	inBlockComment := false
	heredoc := ""

	for _, raw := range lines {

		line := strings.TrimSpace(raw)

		if inBlockComment {

			result.WriteString(raw)
			result.WriteByte('\n')

			if strings.Contains(raw, "*/") {
				inBlockComment = false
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

		if line == "" {
			result.WriteByte('\n')
			continue
		}

		if strings.Contains(line, "<<<") {
			heredoc = heredocName(line)
		}

		if strings.Contains(line, "/*") && strings.Contains(line, "*/") == false {
			inBlockComment = true
		}

		lower := strings.ToLower(line)

		if isPHPDedent(lower) && indent > 0 {
			indent--
		}

		writePHPIndent(&result, indent)
		result.WriteString(line)
		result.WriteByte('\n')

		if isPHPMiddle(lower) {
			indent++
		}

		opens, closes := countPHPBraces(line)
		indent += opens - closes

		if indent < 0 {
			indent = 0
		}

	}

	output := strings.TrimRight(result.String(), " \t\n")

	if output == "" {
		return ""
	}

	return output + "\n"

}

func writePHPIndent(result *strings.Builder, indent int) {

	for index := 0; index < indent; index++ {
		result.WriteByte('\t')
	}

}

func isPHPDedent(lower string) bool {

	return strings.HasPrefix(lower, "}") ||
		strings.HasPrefix(lower, "else") ||
		strings.HasPrefix(lower, "elseif") ||
		strings.HasPrefix(lower, "case ") ||
		lower == "default:" ||
		strings.HasPrefix(lower, "endif") ||
		strings.HasPrefix(lower, "endfor") ||
		strings.HasPrefix(lower, "endforeach") ||
		strings.HasPrefix(lower, "endwhile") ||
		strings.HasPrefix(lower, "endswitch")

}

func isPHPMiddle(lower string) bool {

	return strings.HasPrefix(lower, "else") ||
		strings.HasPrefix(lower, "elseif") ||
		strings.HasPrefix(lower, "case ") ||
		lower == "default:"

}

func countPHPBraces(line string) (int, int) {

	opens := 0
	closes := 0
	quote := byte(0)

	for index := 0; index < len(line); index++ {

		current := line[index]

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

		if current == '\'' || current == '"' {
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
