package json

import "bytes"
import "encoding/json"

func Supports(buffer []byte) bool {

	trimmed := bytes.TrimSpace(buffer)

	if len(trimmed) == 0 {
		return false
	}

	if trimmed[0] != '{' && trimmed[0] != '[' {
		return false
	}

	return json.Valid(trimmed)

}
