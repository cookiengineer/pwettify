package powershell

import "strings"

func Supports(buffer []byte) bool {

	text := strings.ToLower(string(buffer))

	return strings.Contains(text, "param(") ||
		strings.Contains(text, "$") ||
		strings.Contains(text, "function ") ||
		strings.Contains(text, "write-") ||
		strings.Contains(text, "get-") ||
		strings.Contains(text, "set-")

}
