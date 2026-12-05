package python

import "strings"

func Supports(buffer []byte) bool {

	text := strings.ToLower(string(buffer))

	return strings.Contains(text, "def ") ||
		strings.Contains(text, "class ") ||
		strings.Contains(text, "import ") ||
		strings.Contains(text, "from ") ||
		strings.Contains(text, "print(") ||
		strings.Contains(text, "return ")

}
