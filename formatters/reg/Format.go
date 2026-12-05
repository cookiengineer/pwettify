package reg

import "encoding/binary"
import "strings"
import "unicode/utf16"

func Format(buffer []byte) ([]byte, error) {

	text := decode(buffer)
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	lines := strings.Split(text, "\n")

	var result strings.Builder
	continuation := false

	for _, raw := range lines {

		trimmed := strings.TrimSpace(raw)

		if trimmed == "" {
			result.WriteByte('\n')
			continuation = false
			continue
		}

		if strings.HasPrefix(trimmed, ";") || strings.HasPrefix(trimmed, "#") {
			result.WriteString(trimmed)
			result.WriteByte('\n')
			continuation = false
			continue
		}

		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			result.WriteString(trimmed)
			result.WriteByte('\n')
			continuation = false
			continue
		}

		if continuation {

			result.WriteByte('\t')
			result.WriteString(trimmed)
			result.WriteByte('\n')

			continuation = strings.HasSuffix(trimmed, "\\")
			continue

		}

		key, value, ok := splitValue(trimmed)

		if ok == false {
			result.WriteString(trimmed)
			result.WriteByte('\n')
			continue
		}

		result.WriteString(key + "=" + value)
		result.WriteByte('\n')

		continuation = strings.HasPrefix(value, "hex:") && strings.HasSuffix(trimmed, "\\")

	}

	output := strings.TrimRight(result.String(), " \t\n")

	if output == "" {
		return []byte{}, nil
	}

	return []byte(output + "\n"), nil

}

func splitValue(input string) (string, string, bool) {

	quote := false

	for index := 0; index < len(input); index++ {

		current := input[index]

		if current == '"' {
			quote = !quote
			continue
		}

		if quote {
			continue
		}

		if current == '=' {
			return strings.TrimSpace(input[:index]), strings.TrimSpace(input[index+1:]), true
		}

	}

	return "", "", false

}

func decode(buffer []byte) string {

	if len(buffer) >= 2 {

		if buffer[0] == 0xFF && buffer[1] == 0xFE {
			return decodeUTF16(buffer[2:], binary.LittleEndian)
		}

		if buffer[0] == 0xFE && buffer[1] == 0xFF {
			return decodeUTF16(buffer[2:], binary.BigEndian)
		}

	}

	return string(buffer)

}

func decodeUTF16(buffer []byte, order binary.ByteOrder) string {

	units := make([]uint16, 0, len(buffer)/2)

	for index := 0; index+1 < len(buffer); index += 2 {
		units = append(units, order.Uint16(buffer[index:index+2]))
	}

	return string(utf16.Decode(units))

}
