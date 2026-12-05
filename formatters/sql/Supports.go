package sql

import "bytes"
import "strings"

func Supports(buffer []byte) bool {

	trimmed := bytes.TrimSpace(buffer)

	if len(trimmed) == 0 || bytes.IndexByte(trimmed, 0) >= 0 {
		return false
	}

	if bytes.Contains(trimmed, []byte("<?php")) {
		return false
	}

	tokens, err := tokenize(trimmed)

	if err != nil {
		return false
	}

	for _, current := range tokens {

		if current.kind == tokenComment {
			continue
		}

		if current.kind != tokenWord {
			return false
		}

		switch strings.ToUpper(current.text) {
		case "SELECT", "INSERT", "UPDATE", "DELETE", "CREATE", "ALTER", "DROP", "WITH", "PRAGMA", "EXPLAIN", "TRUNCATE", "REPLACE", "MERGE", "GRANT", "REVOKE", "BEGIN", "COMMIT", "ROLLBACK", "CALL", "DECLARE", "SHOW", "DESCRIBE", "USE":
			return true
		}

		return false

	}

	return false

}
