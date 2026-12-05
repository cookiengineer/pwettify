package reg

import "strings"

func Supports(buffer []byte) bool {

	text := decode(buffer)

	return strings.Contains(text, "Windows Registry Editor Version") ||
		strings.Contains(text, "REGEDIT4") ||
		strings.Contains(text, "[HKEY_")

}
