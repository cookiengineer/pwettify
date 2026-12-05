package vbscript

import "strings"

func Supports(buffer []byte) bool {

	text := strings.ToLower(string(buffer))

	return strings.Contains(text, "option explicit") ||
		strings.Contains(text, "end sub") ||
		strings.Contains(text, "end function") ||
		strings.Contains(text, "wscript.") ||
		strings.Contains(text, "createobject(") ||
		strings.Contains(text, "dim ")

}
