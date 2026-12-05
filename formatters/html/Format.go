package html

import "golang.org/x/net/html"
import "bytes"

func Format(buffer []byte) ([]byte, error) {

	var result bytes.Buffer

	root, err := html.Parse(bytes.NewReader(buffer))

	if err != nil {
		return nil, err
	}

	renderIndent(&result, root, 0)

	return result.Bytes(), nil

}
