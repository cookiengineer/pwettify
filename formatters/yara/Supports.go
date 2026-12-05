package yara

import "strings"

func Supports(buffer []byte) bool {

	text := strings.ToLower(string(buffer))

	return strings.Contains(text, "rule ") &&
		(strings.Contains(text, "condition:") || strings.Contains(text, "strings:"))

}
