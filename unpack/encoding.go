package unpack

import "bytes"
import "encoding/base64"
import "encoding/binary"
import "encoding/hex"
import "strings"
import "unicode/utf16"

func detectUTF16(buffer []byte) bool {
	return len(buffer) >= 2 && ((buffer[0] == 0xff && buffer[1] == 0xfe) || (buffer[0] == 0xfe && buffer[1] == 0xff))
}

func decodeUTF16(buffer []byte) ([]byte, string, error) {

	var order binary.ByteOrder = binary.LittleEndian

	if buffer[0] == 0xfe && buffer[1] == 0xff {
		order = binary.BigEndian
	}

	units := make([]uint16, 0, (len(buffer)-2)/2)

	for index := 2; index+1 < len(buffer); index += 2 {
		units = append(units, order.Uint16(buffer[index:index+2]))
	}

	return []byte(string(utf16.Decode(units))), "", nil

}

func DecodeBase64(buffer []byte) ([]byte, string, error) {
	return decodeBase64(buffer)
}

func DecodeHex(buffer []byte) ([]byte, string, error) {
	return decodeHex(buffer)
}

func DecodeUTF16(buffer []byte) ([]byte, string, error) {
	return decodeUTF16(buffer)
}

func detectBase64(buffer []byte) bool {

	compact := compactBase64(buffer)

	if len(compact) < 32 {
		return false
	}

	decoded, err := decodeBase64String(string(compact))

	if err != nil {
		return false
	}

	if isKnownMagic(decoded) {
		return true
	}

	return len(compact) >= 64 && LooksText(decoded)

}

func decodeBase64(buffer []byte) ([]byte, string, error) {

	compact := compactBase64(buffer)

	if len(compact) == 0 {
		return nil, "", nil
	}

	decoded, err := decodeBase64String(string(compact))

	if err != nil {
		return nil, "", err
	}

	return decoded, "", nil

}

func decodeBase64String(value string) ([]byte, error) {

	if strings.ContainsAny(value, "-_") {

		if len(value)%4 == 0 && strings.Contains(value, "=") {
			return base64.URLEncoding.DecodeString(value)
		}

		return base64.RawURLEncoding.DecodeString(value)

	}

	if len(value)%4 == 0 && strings.Contains(value, "=") {
		return base64.StdEncoding.DecodeString(value)
	}

	return base64.RawStdEncoding.DecodeString(value)

}

func compactBase64(buffer []byte) []byte {

	buffer = bytes.TrimSpace(buffer)
	compact := make([]byte, 0, len(buffer))

	for _, current := range buffer {

		if current == ' ' || current == '\t' || current == '\r' || current == '\n' {
			continue
		}

		if isBase64Byte(current) == false {
			return nil
		}

		compact = append(compact, current)

	}

	return compact

}

func isBase64Byte(value byte) bool {
	return (value >= 'A' && value <= 'Z') ||
		(value >= 'a' && value <= 'z') ||
		(value >= '0' && value <= '9') ||
		value == '+' || value == '/' || value == '=' ||
		value == '-' || value == '_'
}

func detectHex(buffer []byte) bool {

	compact := compactHex(buffer)

	if len(compact) < 64 || len(compact)%2 != 0 {
		return false
	}

	decoded, err := hex.DecodeString(string(compact))

	if err != nil {
		return false
	}

	return LooksText(decoded) || isKnownMagic(decoded)

}

func decodeHex(buffer []byte) ([]byte, string, error) {

	compact := compactHex(buffer)

	if len(compact) == 0 {
		return nil, "", nil
	}

	decoded, err := hex.DecodeString(string(compact))

	if err != nil {
		return nil, "", err
	}

	return decoded, "", nil

}

func compactHex(buffer []byte) []byte {

	buffer = bytes.TrimSpace(buffer)
	compact := make([]byte, 0, len(buffer))

	for _, current := range buffer {

		if current == ' ' || current == '\t' || current == '\r' || current == '\n' {
			continue
		}

		if (current >= '0' && current <= '9') || (current >= 'a' && current <= 'f') || (current >= 'A' && current <= 'F') {
			compact = append(compact, current)
			continue
		}

		return nil

	}

	return compact

}
