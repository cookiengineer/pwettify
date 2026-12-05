package golang

import "bytes"
import "go/parser"
import "go/token"

func Supports(buffer []byte) bool {

	trimmed := bytes.TrimSpace(buffer)

	if len(trimmed) == 0 || bytes.IndexByte(trimmed, 0) >= 0 {
		return false
	}

	_, err := parser.ParseFile(token.NewFileSet(), "", buffer, parser.ParseComments)

	return err == nil

}
