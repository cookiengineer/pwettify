package lua

import "strings"

func Supports(buffer []byte) bool {

	text := strings.ToLower(string(buffer))

	return strings.Contains(text, "function ") ||
		strings.Contains(text, "local ") ||
		strings.Contains(text, "then") ||
		strings.Contains(text, "end") ||
		strings.Contains(text, "require(")

}
