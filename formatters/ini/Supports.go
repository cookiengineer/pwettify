package ini

import "strings"

func Supports(buffer []byte) bool {

	text := string(buffer)
	text = strings.TrimPrefix(text, "\ufeff")

	trimmed := strings.TrimSpace(text)

	if trimmed == "" || strings.ContainsRune(trimmed, 0) {
		return false
	}

	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "<") {
		return false
	}

	lines := parse(buffer)

	sections := 0
	keyValues := 0
	equalsValues := 0
	bare := 0

	for _, current := range lines {

		switch current.kind {
		case lineSection:
			sections++
		case lineKeyValue:
			keyValues++
			if current.separator == "=" {
				equalsValues++
			}
		case lineBare:
			bare++
		}

	}

	if sections > 0 {
		return keyValues > 0 || bare == 0
	}

	return equalsValues >= 2 && bare == 0

}
