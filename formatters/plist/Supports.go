package plist

import "bytes"
import "strings"

func Supports(buffer []byte) bool {

	if bytes.HasPrefix(buffer, []byte("bplist00")) {
		return true
	}

	return strings.Contains(string(buffer), "<plist")

}
