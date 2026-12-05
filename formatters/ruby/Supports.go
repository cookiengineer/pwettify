package ruby

import "strings"

func Supports(buffer []byte) bool {

	text := strings.ToLower(string(buffer))

	return strings.Contains(text, "def ") ||
		strings.Contains(text, "class ") ||
		strings.Contains(text, "module ") ||
		strings.Contains(text, "require ") ||
		strings.Contains(text, " do |")

}
