package xml

import "bytes"
import "encoding/xml"
import "io"

func Format(buffer []byte) ([]byte, error) {

	var result bytes.Buffer

	decoder := xml.NewDecoder(bytes.NewReader(buffer))

	encoder := xml.NewEncoder(&result)
	encoder.Indent("", "\t")

	for {

		token, err1 := decoder.Token()

		if err1 == io.EOF {
			break
		} else if err1 != nil {
			return nil, err1
		}

		if err2 := encoder.EncodeToken(token); err2 != nil {
			return nil, err2
		}

	}

	if err := encoder.Flush(); err != nil {
		return nil, err
	}

	return result.Bytes(), nil

}
