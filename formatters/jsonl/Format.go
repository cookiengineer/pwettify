package jsonl

import "bytes"
import "encoding/json"
import "strings"

func Format(buffer []byte) ([]byte, error) {

	lines := bytes.Split(buffer, []byte("\n"))

	var result bytes.Buffer

	for _, line := range lines {

		trimmed := bytes.TrimSpace(line)

		if len(trimmed) == 0 {
			result.WriteByte('\n')
			continue
		}

		var formatted bytes.Buffer

		if err := json.Indent(&formatted, trimmed, "", "\t"); err != nil {
			return nil, err
		}

		result.Write(formatted.Bytes())
		result.WriteByte('\n')

	}

	output := strings.TrimRight(result.String(), "\n")

	if output == "" {
		return []byte{}, nil
	}

	return []byte(output + "\n"), nil

}
