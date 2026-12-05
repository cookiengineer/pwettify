package unpack

import "bytes"
import "compress/zlib"
import "encoding/ascii85"
import "encoding/hex"
import "fmt"
import "regexp"
import "strconv"
import "strings"

var pdfObjectPattern = regexp.MustCompile(`(?s)(\d+)\s+\d+\s+obj(.*?)endobj`)
var pdfStreamPattern = regexp.MustCompile(`(?s)stream\r?\n(.*?)\r?\nendstream`)
var pdfScriptPattern = regexp.MustCompile(`/(?:JS|JavaScript)\b`)

func ExtractPDFJavaScript(buffer []byte) ([]byte, bool) {

	scripts, ok := ExtractPDFScripts(buffer)

	if ok == false {
		return nil, false
	}

	var result strings.Builder

	for index, script := range scripts {
		fmt.Fprintf(&result, "// === PDF JavaScript %d ===\n", index+1)
		result.WriteString(script)
		result.WriteString("\n")
	}

	return []byte(result.String()), true

}

func ExtractPDFScripts(buffer []byte) ([]string, bool) {

	if bytes.HasPrefix(buffer, []byte("%PDF-")) == false {
		return nil, false
	}

	content := string(buffer)
	objects := make(map[int]string)

	for _, match := range pdfObjectPattern.FindAllStringSubmatch(content, -1) {

		number, err := strconv.Atoi(match[1])

		if err == nil {
			objects[number] = match[2]
		}

	}

	corpus := make([]string, 0, len(objects)+2)
	corpus = append(corpus, content)

	for _, body := range objects {
		corpus = append(corpus, body)
		corpus = append(corpus, decompressPDFStreams(body)...)
	}

	corpus = append(corpus, decompressPDFStreams(content)...)

	scripts := make([]string, 0)
	seen := make(map[string]bool)

	for _, text := range corpus {

		for _, script := range extractPDFScripts(text, objects, 0) {

			if script == "" || seen[script] {
				continue
			}

			seen[script] = true
			scripts = append(scripts, script)

		}

	}

	if len(scripts) == 0 {
		return nil, false
	}

	return scripts, true

}

func decompressPDFStreams(content string) []string {

	streams := make([]string, 0)
	offset := 0

	for {

		match := pdfStreamPattern.FindStringSubmatchIndex(content[offset:])

		if match == nil {
			break
		}

		start := offset + match[0]
		dataStart := offset + match[2]
		dataEnd := offset + match[3]

		dictionaryStart := start - 512

		if dictionaryStart < 0 {
			dictionaryStart = 0
		}

		dictionary := content[dictionaryStart:start]
		data := []byte(content[dataStart:dataEnd])

		decoded := decodePDFStream(dictionary, data)

		if len(decoded) > 0 {
			streams = append(streams, string(decoded))
		}

		offset = offset + match[1]

	}

	return streams

}

func decodePDFStream(dictionary string, data []byte) []byte {

	switch {

	case strings.Contains(dictionary, "/FlateDecode") || strings.Contains(dictionary, "/Fl"):

		reader, err := zlib.NewReader(bytes.NewReader(data))

		if err != nil {
			return nil
		}

		defer reader.Close()

		decoded, err := readLimited(reader)

		if err != nil {
			return nil
		}

		return decoded

	case strings.Contains(dictionary, "/ASCIIHexDecode"):

		text := strings.Map(func(value rune) rune {
			if value == ' ' || value == '\t' || value == '\r' || value == '\n' {
				return -1
			}
			return value
		}, string(data))

		text = strings.TrimSuffix(text, ">")

		if len(text)%2 != 0 {
			text += "0"
		}

		decoded, err := hex.DecodeString(text)

		if err != nil {
			return nil
		}

		return decoded

	case strings.Contains(dictionary, "/ASCII85Decode"):

		text := strings.TrimSpace(string(data))
		text = strings.TrimPrefix(text, "<~")
		text = strings.TrimSuffix(text, "~>")

		decoded := make([]byte, len(text))
		length, _, err := ascii85.Decode(decoded, []byte(text), true)

		if err != nil {
			return nil
		}

		return decoded[:length]

	}

	return data

}

func extractPDFScripts(text string, objects map[int]string, depth int) []string {

	if depth > 4 {
		return nil
	}

	scripts := make([]string, 0)

	for _, match := range pdfScriptPattern.FindAllStringIndex(text, -1) {

		value := text[match[1]:]

		if number, ok := parsePDFReference(value); ok {

			if body, exists := objects[number]; exists {
				scripts = append(scripts, extractPDFScripts(body, objects, depth+1)...)
			}

			continue

		}

		script, ok := parsePDFValue(value, objects, depth)

		if ok && script != "" {
			scripts = append(scripts, script)
		}

	}

	return scripts

}

func parsePDFReference(value string) (int, bool) {

	value = strings.TrimLeft(value, " \t\r\n")
	fields := strings.Fields(value)

	if len(fields) < 3 || fields[2] != "R" {
		return 0, false
	}

	number, err := strconv.Atoi(fields[0])

	if err != nil {
		return 0, false
	}

	return number, true

}

func parsePDFValue(value string, objects map[int]string, depth int) (string, bool) {

	value = strings.TrimLeft(value, " \t\r\n")

	if len(value) == 0 {
		return "", false
	}

	switch value[0] {

	case '(':
		script, _, ok := parsePDFLiteralString(value, 0)
		return script, ok

	case '<':

		if len(value) > 1 && value[1] == '<' {
			return "", false
		}

		return parsePDFHexString(value)

	case '[':
		return parsePDFArray(value, objects, depth)

	}

	return "", false

}

func parsePDFLiteralString(value string, start int) (string, int, bool) {

	var result strings.Builder
	depth := 1

	for index := start + 1; index < len(value); index++ {

		current := value[index]

		switch current {

		case '\\':

			index++

			if index >= len(value) {
				return result.String(), len(value), true
			}

			escaped := value[index]

			switch escaped {
			case 'n':
				result.WriteByte('\n')
			case 'r':
				result.WriteByte('\r')
			case 't':
				result.WriteByte('\t')
			case 'b':
				result.WriteByte('\b')
			case 'f':
				result.WriteByte('\f')
			case '(', ')', '\\':
				result.WriteByte(escaped)
			case '\r', '\n':
				// line continuation
			default:
				if escaped >= '0' && escaped <= '7' {

					octal := string(escaped)

					for length := 1; length < 3 && index+1 < len(value); length++ {

						next := value[index+1]

						if next < '0' || next > '7' {
							break
						}

						octal += string(next)
						index++

					}

					number, err := strconv.ParseUint(octal, 8, 8)

					if err == nil {
						result.WriteByte(byte(number))
					}

				} else {
					result.WriteByte(escaped)
				}
			}

		case '(':
			depth++
			result.WriteByte(current)

		case ')':
			depth--
			if depth == 0 {
				return result.String(), index + 1, true
			}
			result.WriteByte(current)

		default:
			result.WriteByte(current)

		}

	}

	return result.String(), len(value), true

}

func parsePDFHexString(value string) (string, bool) {

	end := strings.IndexByte(value, '>')

	if end < 0 {
		return "", false
	}

	text := strings.Map(func(current rune) rune {
		if current == ' ' || current == '\t' || current == '\r' || current == '\n' {
			return -1
		}
		return current
	}, value[1:end])

	if len(text)%2 != 0 {
		text += "0"
	}

	decoded, err := hex.DecodeString(text)

	if err != nil {
		return "", false
	}

	return string(decoded), true

}

func parsePDFArray(value string, objects map[int]string, depth int) (string, bool) {

	var result strings.Builder
	index := 1

	for index < len(value) {

		for index < len(value) && (value[index] == ' ' || value[index] == '\t' || value[index] == '\r' || value[index] == '\n') {
			index++
		}

		if index >= len(value) {
			break
		}

		if value[index] == ']' {
			return result.String(), true
		}

		if value[index] == '(' {

			script, consumed, _ := parsePDFLiteralString(value, index)

			result.WriteString(script)
			index = consumed
			continue

		}

		if value[index] == '<' {

			script, _ := parsePDFHexString(value[index:])

			end := strings.IndexByte(value[index:], '>')

			if end < 0 {
				break
			}

			result.WriteString(script)
			index += end + 1
			continue

		}

		index++

	}

	return result.String(), true

}
