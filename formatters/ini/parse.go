package ini

import "strings"
import "unicode"

func parse(buffer []byte) []line {

	text := string(buffer)
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	rawLines := strings.Split(text, "\n")
	lines := make([]line, 0, len(rawLines))

	for index, raw := range rawLines {

		trimmed := strings.TrimSpace(raw)

		if trimmed == "" {
			lines = append(lines, line{kind: lineBlank})
			continue
		}

		if strings.HasPrefix(trimmed, ";") || strings.HasPrefix(trimmed, "#") {
			lines = append(lines, line{kind: lineComment, text: trimmed})
			continue
		}

		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {

			section := strings.TrimSpace(trimmed[1 : len(trimmed)-1])

			if section != "" {
				lines = append(lines, line{kind: lineSection, section: section})
				continue
			}

		}

		if index > 0 && (strings.HasPrefix(raw, " ") || strings.HasPrefix(raw, "\t")) && len(lines) > 0 {

			previous := lines[len(lines)-1]

			if previous.kind == lineKeyValue || previous.kind == lineContinuation {
				lines = append(lines, line{kind: lineContinuation, text: trimmed})
				continue
			}

		}

		key, value, separator, inline, hasInline := splitKeyValue(trimmed)

		if separator != "" && key != "" {
			lines = append(lines, line{
				kind:             lineKeyValue,
				key:              key,
				value:            value,
				separator:        separator,
				inlineComment:    inline,
				hasInlineComment: hasInline,
			})
			continue
		}

		lines = append(lines, line{kind: lineBare, text: trimmed})

	}

	return lines

}

func splitKeyValue(input string) (string, string, string, string, bool) {

	quote := byte(0)
	index := -1

	for i := 0; i < len(input); i++ {

		current := input[i]

		if quote != 0 {
			if current == quote {
				quote = 0
			}
			continue
		}

		if current == '\'' || current == '"' {
			quote = current
			continue
		}

		if current == '=' || current == ':' {
			index = i
			break
		}

	}

	if index < 0 {
		return "", "", "", "", false
	}

	key := strings.TrimSpace(input[:index])
	value := strings.TrimSpace(input[index+1:])

	if validKey(key) == false {
		return "", "", "", "", false
	}

	separator := string(input[index])

	value, inline, hasInline := splitInlineComment(value)

	return key, value, separator, inline, hasInline

}

func splitInlineComment(value string) (string, string, bool) {

	quote := byte(0)

	for i := 0; i < len(value); i++ {

		current := value[i]

		if quote != 0 {
			if current == quote {
				quote = 0
			}
			continue
		}

		if current == '\'' || current == '"' {
			quote = current
			continue
		}

		if current == ';' || current == '#' {

			if i == 0 || value[i-1] == ' ' || value[i-1] == '\t' {
				return strings.TrimSpace(value[:i]), value[i:], true
			}

		}

	}

	return strings.TrimSpace(value), "", false

}

func validKey(key string) bool {

	if key == "" {
		return false
	}

	for _, current := range key {

		if unicode.IsLetter(current) || unicode.IsDigit(current) {
			continue
		}

		switch current {
		case '_', '-', '.', '[', ']', ' ', '\t':
			continue
		default:
			return false
		}

	}

	return true

}
