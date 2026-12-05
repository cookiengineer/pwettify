package unpack

import "bytes"
import "encoding/base64"
import "encoding/binary"
import "strings"
import "unicode/utf16"

func DecodePowerShellEncodedCommands(buffer []byte) ([]byte, bool) {

	text := string(buffer)
	lower := strings.ToLower(text)

	decoded := make([]string, 0)
	offset := 0

	for offset < len(lower) {

		index := strings.Index(lower[offset:], "-encodedcommand")
		flagLength := len("-encodedcommand")

		if index < 0 {
			index = strings.Index(lower[offset:], "-enc")
			flagLength = len("-enc")
		}

		if index < 0 {
			break
		}

		flagEnd := offset + index + flagLength

		if flagEnd < len(text) {
			next := text[flagEnd]
			if next != ' ' && next != '\t' && next != '\'' && next != '"' && next != ':' && next != '=' {
				offset = flagEnd
				continue
			}
		}

		start := flagEnd

		for start < len(text) && (text[start] == ' ' || text[start] == '\t') {
			start++
		}

		quote := byte(0)

		if start < len(text) && (text[start] == '\'' || text[start] == '"') {
			quote = text[start]
			start++
		}

		end := start

		for end < len(text) && isBase64Byte(text[end]) {
			end++
		}

		if end == start {
			offset = start
			continue
		}

		value := text[start:end]

		if quote != 0 && end < len(text) && text[end] == quote {
			end++
		}

		raw, err := base64.StdEncoding.DecodeString(value)

		if err != nil {
			raw, err = base64.RawStdEncoding.DecodeString(value)
		}

		if err == nil && len(raw) > 0 {
			decoded = append(decoded, decodePowerShellUTF16(raw))
		}

		offset = end

	}

	if len(decoded) == 0 {
		return buffer, false
	}

	var result bytes.Buffer

	result.Write(buffer)

	if len(buffer) > 0 && buffer[len(buffer)-1] != '\n' {
		result.WriteByte('\n')
	}

	for _, command := range decoded {
		result.WriteString("# === decoded -EncodedCommand ===\n")
		result.WriteString(command)

		if strings.HasSuffix(command, "\n") == false {
			result.WriteByte('\n')
		}

		result.WriteByte('\n')
	}

	return result.Bytes(), true

}

func decodePowerShellUTF16(buffer []byte) string {

	units := make([]uint16, 0, len(buffer)/2)

	for index := 0; index+1 < len(buffer); index += 2 {
		units = append(units, binary.LittleEndian.Uint16(buffer[index:index+2]))
	}

	return string(utf16.Decode(units))

}
