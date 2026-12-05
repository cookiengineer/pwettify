package batch

import "strings"

func Supports(buffer []byte) bool {

	text := strings.ToLower(string(buffer))

	return strings.Contains(text, "@echo") ||
		strings.Contains(text, "\nrem ") ||
		strings.Contains(text, "\nset ") ||
		strings.Contains(text, "\nif ") ||
		strings.Contains(text, "\nfor ") ||
		strings.Contains(text, "\ngoto ") ||
		strings.Contains(text, "\ncall ") ||
		strings.Contains(text, "%")

}
