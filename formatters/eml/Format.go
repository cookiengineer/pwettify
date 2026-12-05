package eml

import "bytes"
import "encoding/base64"
import "io"
import "mime"
import "mime/multipart"
import "mime/quotedprintable"
import "net/mail"
import "net/textproto"
import "pwettify/unpack"
import "sort"
import "strings"

func Format(buffer []byte) ([]byte, error) {

	message, err := mail.ReadMessage(bytes.NewReader(buffer))

	if err != nil {
		return nil, err
	}

	var result strings.Builder

	writeHeaders(&result, textproto.MIMEHeader(message.Header))

	result.WriteByte('\n')

	body, err := io.ReadAll(io.LimitReader(message.Body, unpack.MaxDecodedSize))

	if err != nil {
		return nil, err
	}

	contentType := message.Header.Get("Content-Type")
	mediaType, parameters, _ := mime.ParseMediaType(contentType)

	if strings.HasPrefix(mediaType, "multipart/") && parameters["boundary"] != "" {
		writeMultipart(&result, body, parameters["boundary"], 1)
	} else {
		writePartBody(&result, body, mediaType)
	}

	output := strings.TrimRight(result.String(), " \t\n")

	if output == "" {
		return []byte{}, nil
	}

	return []byte(output + "\n"), nil

}

func writeHeaders(result *strings.Builder, header textproto.MIMEHeader) {

	keys := make([]string, 0, len(header))

	for key := range header {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	decoder := new(mime.WordDecoder)

	for _, key := range keys {

		for _, value := range header[key] {

			if decoded, err := decoder.DecodeHeader(value); err == nil {
				value = decoded
			}

			result.WriteString(textproto.CanonicalMIMEHeaderKey(key) + ": " + value + "\n")

		}

	}

}

func writeMultipart(result *strings.Builder, body []byte, boundary string, depth int) {

	if depth > 8 {
		return
	}

	reader := multipart.NewReader(bytes.NewReader(body), boundary)
	index := 0

	for {

		part, err := reader.NextPart()

		if err == io.EOF {
			break
		} else if err != nil {
			result.WriteString("[multipart error: " + err.Error() + "]\n")
			return
		}

		index++

		result.WriteString("=== part " + intString(index) + " ===\n")
		writeHeaders(result, part.Header)
		result.WriteByte('\n')

		data, err := decodePart(part.Header, part)

		if err != nil {
			result.WriteString("[part error: " + err.Error() + "]\n\n")
			continue
		}

		mediaType, parameters, _ := mime.ParseMediaType(part.Header.Get("Content-Type"))

		if strings.HasPrefix(mediaType, "multipart/") && parameters["boundary"] != "" {
			writeMultipart(result, data, parameters["boundary"], depth+1)
		} else {
			writePartBody(result, data, mediaType)
		}

		result.WriteByte('\n')

	}

}

func writePartBody(result *strings.Builder, body []byte, mediaType string) {

	if isText(mediaType) || unpack.LooksText(body) {

		result.Write(body)

		if len(body) > 0 && body[len(body)-1] != '\n' {
			result.WriteByte('\n')
		}

	} else {
		result.WriteString("[binary, " + intString(len(body)) + " bytes, " + mediaType + "]\n")
	}

}

func decodePart(header textproto.MIMEHeader, reader io.Reader) ([]byte, error) {

	encoding := strings.ToLower(strings.TrimSpace(header.Get("Content-Transfer-Encoding")))

	switch encoding {

	case "base64":
		return io.ReadAll(io.LimitReader(base64.NewDecoder(base64.StdEncoding, reader), unpack.MaxDecodedSize))

	case "quoted-printable":
		return io.ReadAll(io.LimitReader(quotedprintable.NewReader(reader), unpack.MaxDecodedSize))

	default:
		return io.ReadAll(io.LimitReader(reader, unpack.MaxDecodedSize))

	}

}

func isText(mediaType string) bool {

	if strings.HasPrefix(mediaType, "text/") {
		return true
	}

	switch mediaType {
	case "application/json", "application/xml", "application/javascript", "application/x-www-form-urlencoded":
		return true
	}

	return false

}

func intString(value int) string {

	if value == 0 {
		return "0"
	}

	var digits [20]byte
	index := len(digits)

	for value > 0 {
		index--
		digits[index] = byte('0' + value%10)
		value /= 10
	}

	return string(digits[index:])

}
