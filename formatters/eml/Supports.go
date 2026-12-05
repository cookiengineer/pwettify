package eml

import "strings"

func Supports(buffer []byte) bool {

	text := string(buffer)

	return strings.Contains(text, "MIME-Version:") ||
		(strings.Contains(text, "From:") && strings.Contains(text, "Subject:")) ||
		strings.Contains(text, "Content-Type:")

}
