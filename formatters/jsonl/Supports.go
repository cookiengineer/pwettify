package jsonl

import "bytes"
import "encoding/json"

func Supports(buffer []byte) bool {

	trimmed := bytes.TrimSpace(buffer)

	if len(trimmed) == 0 || bytes.IndexByte(trimmed, 0) >= 0 {
		return false
	}

	lines := bytes.Split(trimmed, []byte("\n"))
	valid := 0

	for _, line := range lines {

		line = bytes.TrimSpace(line)

		if len(line) == 0 {
			continue
		}

		if json.Valid(line) == false {
			return false
		}

		valid++

	}

	return valid >= 2

}
