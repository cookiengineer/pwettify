package csv

import "bytes"

func Supports(buffer []byte) bool {

	trimmed := bytes.TrimSpace(buffer)

	if len(trimmed) == 0 || bytes.IndexByte(trimmed, 0) >= 0 {
		return false
	}

	if trimmed[0] == '{' || trimmed[0] == '[' || trimmed[0] == '<' {
		return false
	}

	_, ok := detectDelimiter(trimmed)

	return ok

}

func detectDelimiter(buffer []byte) (rune, bool) {

	best := ','
	bestScore := -1

	for _, delimiter := range []rune{',', ';', '\t', '|'} {

		records, err := readRecords(buffer, delimiter)

		if err != nil || len(records) < 2 {
			continue
		}

		width := len(records[0])

		if width < 2 {
			continue
		}

		consistent := true

		for _, record := range records {
			if len(record) != width {
				consistent = false
				break
			}
		}

		if consistent == false {
			continue
		}

		score := width*100 + len(records)

		if score > bestScore {
			bestScore = score
			best = delimiter
		}

	}

	return best, bestScore >= 0

}
