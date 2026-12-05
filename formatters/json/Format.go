package json

import "bytes"
import "encoding/json"

func Format(buffer []byte) ([]byte, error) {

	var result bytes.Buffer

	if err := json.Indent(&result, buffer, "", "\t"); err != nil {
		return nil, err
	}

	return result.Bytes(), nil

}
