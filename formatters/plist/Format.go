package plist

import "bytes"
import "howett.net/plist"
import "pwettify/formatters/xml"

func Format(buffer []byte) ([]byte, error) {

	if bytes.HasPrefix(buffer, []byte("bplist00")) {

		var data interface{}

		if _, err := plist.Unmarshal(buffer, &data); err != nil {
			return nil, err
		}

		return plist.MarshalIndent(data, plist.XMLFormat, "\t")

	}

	return xml.Format(buffer)

}
