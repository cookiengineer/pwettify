package ruby

import "strings"

func Format(buffer []byte) ([]byte, error) {

	text := string(buffer)
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	lines := strings.Split(text, "\n")

	var result strings.Builder
	indent := 0
	inComment := false
	heredoc := ""

	for _, raw := range lines {

		trimmed := strings.TrimSpace(raw)

		if inComment {

			result.WriteString(raw)
			result.WriteByte('\n')

			if trimmed == "=end" {
				inComment = false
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

		if trimmed == "=begin" {
			result.WriteString(raw)
			result.WriteByte('\n')
			inComment = true
			continue
		}

		if trimmed == "" {
			result.WriteByte('\n')
			continue
		}

		if name := rubyHeredoc(trimmed); name != "" {
			heredoc = name
		}

		if strings.HasPrefix(trimmed, "#") {
			writeIndent(&result, indent)
			result.WriteString(trimmed)
			result.WriteByte('\n')
			continue
		}

		lower := strings.ToLower(trimmed)

		if isDedent(lower) && indent > 0 {
			indent--
		}

		writeIndent(&result, indent)
		result.WriteString(trimmed)
		result.WriteByte('\n')

		if isMiddle(lower) {
			indent++
		}

		indent += rubyOpens(lower)
		indent -= rubyEnds(trimmed)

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

func isDedent(lower string) bool {

	return hasPrefixWord(lower, "end") ||
		hasPrefixWord(lower, "else") ||
		hasPrefixWord(lower, "elsif") ||
		hasPrefixWord(lower, "when") ||
		hasPrefixWord(lower, "rescue") ||
		hasPrefixWord(lower, "ensure")

}

func isMiddle(lower string) bool {

	return hasPrefixWord(lower, "else") ||
		hasPrefixWord(lower, "elsif") ||
		hasPrefixWord(lower, "when") ||
		hasPrefixWord(lower, "rescue") ||
		hasPrefixWord(lower, "ensure")

}

func rubyOpens(lower string) int {

	opens := 0

	for _, keyword := range []string{"def", "class", "module", "if", "unless", "while", "until", "for", "case", "begin"} {

		if hasPrefixWord(lower, keyword) {
			opens++
			break
		}

	}

	if strings.Contains(lower, " do") || lower == "do" {

		already := hasPrefixWord(lower, "while") || hasPrefixWord(lower, "until") || hasPrefixWord(lower, "for")

		if already == false {
			opens++
		}

	}

	return opens

}

func rubyEnds(line string) int {

	return countWord(line, "end")

}

func countWord(line string, word string) int {

	count := 0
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

		if current == '\'' || current == '"' {
			quote = current
			continue
		}

		if isLetter(current) || current == '_' {

			start := index

			for index < len(line) && (isLetter(line[index]) || isDigit(line[index]) || line[index] == '_') {
				index++
			}

			if strings.EqualFold(line[start:index], word) {
				count++
			}

			index--

		}

	}

	return count

}

func rubyHeredoc(line string) string {

	index := strings.Index(line, "<<")

	if index < 0 {
		return ""
	}

	value := line[index+2:]
	value = strings.TrimPrefix(value, "~")
	value = strings.TrimPrefix(value, "-")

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

	for end < len(value) && (isLetter(value[end]) || isDigit(value[end]) || value[end] == '_') {
		end++
	}

	if end == 0 {
		return ""
	}

	return value[:end]

}

func hasPrefixWord(lower string, word string) bool {

	if strings.HasPrefix(lower, word) == false {
		return false
	}

	if len(lower) == len(word) {
		return true
	}

	next := lower[len(word)]

	return next == ' ' || next == '\t' || next == '(' || next == ':'

}

func isLetter(value byte) bool {
	return (value >= 'a' && value <= 'z') || (value >= 'A' && value <= 'Z')
}

func isDigit(value byte) bool {
	return value >= '0' && value <= '9'
}
