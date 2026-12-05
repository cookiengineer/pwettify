package golang

import "go/format"

func Format(buffer []byte) ([]byte, error) {
	return format.Source(buffer)
}
