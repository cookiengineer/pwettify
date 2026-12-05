package toml

import "strings"

func Supports(buffer []byte) bool {

	text := string(buffer)
	text = strings.TrimPrefix(text, "\ufeff")

	for _, line := range strings.Split(text, "\n") {

		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			return true
		}

		if strings.Contains(trimmed, "=") && strings.HasPrefix(trimmed, "#") == false {
			return true
		}

	}

	return false

}
