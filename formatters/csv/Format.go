package csv

import "bytes"
import "encoding/csv"
import "strings"
import "unicode"
import "unicode/utf8"

func Format(buffer []byte) ([]byte, error) {

	delimiter, ok := detectDelimiter(buffer)

	if ok == false {
		delimiter = ','
	}

	return FormatDelimiter(buffer, delimiter)

}

func FormatDelimiter(buffer []byte, delimiter rune) ([]byte, error) {

	records, err := readRecords(buffer, delimiter)

	if err != nil {
		return nil, err
	}

	if len(records) == 0 {
		return buffer, nil
	}

	widths := escapedWidths(records, delimiter)

	var result bytes.Buffer

	writer := csv.NewWriter(&result)
	writer.Comma = delimiter

	for _, record := range records {

		padded := make([]string, len(record))

		for field, value := range record {

			padded[field] = value

			if field < len(record)-1 && field < len(widths) && value != "" {

				escaped := escapeField(value, delimiter)
				padding := widths[field] - utf8.RuneCountInString(escaped)

				if padding > 0 {
					padded[field] = value + strings.Repeat(" ", padding)
				}

			}

		}

		if err := writer.Write(padded); err != nil {
			return nil, err
		}

	}

	writer.Flush()

	if err := writer.Error(); err != nil {
		return nil, err
	}

	return result.Bytes(), nil

}

func escapeField(value string, delimiter rune) string {

	if value == "" {
		return ""
	}

	if value == `\.` {
		return `"\."`
	}

	needsQuotes := strings.ContainsRune(value, delimiter)
	needsQuotes = needsQuotes || strings.ContainsAny(value, "\"\r\n")

	first, _ := utf8.DecodeRuneInString(value)

	if unicode.IsSpace(first) {
		needsQuotes = true
	}

	if needsQuotes == false {
		return value
	}

	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`

}

func escapedWidths(records [][]string, delimiter rune) []int {

	widths := make([]int, 0)

	for _, record := range records {

		for field, value := range record {

			if field >= len(widths) {
				widths = append(widths, 0)
			}

			width := utf8.RuneCountInString(escapeField(value, delimiter))

			if width > widths[field] {
				widths[field] = width
			}

		}

	}

	return widths

}

func readRecords(buffer []byte, delimiter rune) ([][]string, error) {

	buffer = bytes.TrimPrefix(buffer, []byte("\xef\xbb\xbf"))

	reader := csv.NewReader(bytes.NewReader(buffer))
	reader.Comma = delimiter
	reader.FieldsPerRecord = -1

	return reader.ReadAll()

}
