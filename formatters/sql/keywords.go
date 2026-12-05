package sql

import "strings"

var keywordSet = map[string]bool{
	"ADD": true, "ALL": true, "ALTER": true, "AND": true, "ANALYZE": true,
	"AS": true, "ASC": true, "BEGIN": true, "BETWEEN": true, "BIGINT": true,
	"BLOB": true, "BOOL": true, "BOOLEAN": true, "BY": true, "CALL": true,
	"CASE": true, "CHAR": true, "CHECK": true, "COLUMN": true, "COMMIT": true,
	"CONSTRAINT": true, "CREATE": true, "CROSS": true, "CUBE": true,
	"DATE": true, "DATETIME": true, "DECIMAL": true, "DECLARE": true,
	"DEFAULT": true, "DELETE": true, "DESC": true, "DESCRIBE": true,
	"DISTINCT": true, "DOUBLE": true, "DROP": true, "ELSE": true, "END": true,
	"EXCEPT": true, "EXISTS": true, "EXPLAIN": true, "FALSE": true,
	"FETCH": true, "FILTER": true, "FIRST": true, "FLOAT": true,
	"FOREIGN": true, "FROM": true, "FULL": true, "GRANT": true, "GROUP": true,
	"GROUPING": true, "HAVING": true, "IF": true, "IN": true, "INDEX": true,
	"INNER": true, "INSERT": true, "INT": true, "INTEGER": true,
	"INTERSECT": true, "INTO": true, "IS": true, "JOIN": true, "JSON": true,
	"KEY": true, "LATERAL": true, "LEFT": true, "LIKE": true, "LIMIT": true,
	"MATCHED": true, "MERGE": true, "NATURAL": true, "NEXT": true,
	"NOT": true, "NULL": true, "NUMERIC": true, "OFFSET": true, "ON": true,
	"ONLY": true, "OR": true, "ORDER": true, "OUTER": true, "OVER": true,
	"PARTITION": true, "PRAGMA": true, "PRIMARY": true, "QUALIFY": true,
	"RECURSIVE": true, "REFERENCES": true, "RENAME": true, "REPLACE": true,
	"RETURNING": true, "REVOKE": true, "RIGHT": true, "ROLLBACK": true,
	"ROLLUP": true, "ROW": true, "ROWS": true, "SELECT": true,
	"SERIAL": true, "SET": true, "SETS": true, "SHOW": true, "SMALLINT": true,
	"TABLESAMPLE": true, "TEXT": true, "THEN": true, "TIMESTAMP": true,
	"TINYINT": true, "TO": true, "TOP": true, "TRIGGER": true,
	"TRUNCATE": true, "TRUE": true, "UNION": true, "UNIQUE": true,
	"UPDATE": true, "USE": true, "USING": true, "UUID": true,
	"VALUES": true, "VARCHAR": true, "VIEW": true, "WHEN": true,
	"WHERE": true, "WINDOW": true, "WITH": true,
}

var clauseSet = map[string]bool{
	"ALTER": true, "BEGIN": true, "CALL": true, "COMMIT": true,
	"CREATE": true, "CROSS": true, "DECLARE": true, "DELETE": true,
	"DROP": true, "EXCEPT": true, "EXPLAIN": true, "FROM": true,
	"FULL": true, "GRANT": true, "GROUP": true, "HAVING": true,
	"INNER": true, "INSERT": true, "INTERSECT": true, "JOIN": true,
	"LEFT": true, "LIMIT": true, "MERGE": true, "NATURAL": true,
	"OFFSET": true, "ON": true, "ORDER": true, "OUTER": true,
	"PRAGMA": true, "RETURNING": true, "REVOKE": true, "RIGHT": true,
	"ROLLBACK": true, "SELECT": true, "SET": true, "SHOW": true,
	"TRUNCATE": true, "UNION": true, "UPDATE": true,
	"USING": true, "VALUES": true, "WHERE": true, "WINDOW": true,
	"WITH": true,
}

var joinPrefixSet = map[string]bool{
	"CROSS": true, "FULL": true, "INNER": true, "LEFT": true,
	"NATURAL": true, "OUTER": true, "RIGHT": true,
}

var expressionStartSet = map[string]bool{
	"AND": true, "AS": true, "BY": true, "ELSE": true, "HAVING": true,
	"IN": true, "LIMIT": true, "OFFSET": true, "ON": true, "OR": true,
	"RETURNING": true, "SELECT": true, "SET": true, "THEN": true,
	"USING": true, "VALUES": true, "WHEN": true, "WHERE": true,
}

func isKeyword(word string) bool {
	return keywordSet[strings.ToUpper(word)]
}

func isJoinPrefix(word string) bool {
	return joinPrefixSet[strings.ToUpper(word)]
}

func isClause(word string, previous string) bool {

	word = strings.ToUpper(word)
	previous = strings.ToUpper(previous)

	if clauseSet[word] == false {
		return false
	}

	if word == "JOIN" && isJoinPrefix(previous) {
		return false
	}

	if isJoinPrefix(word) && isJoinPrefix(previous) {
		return false
	}

	if word == "FROM" && previous == "DELETE" {
		return false
	}

	return true

}

func isExpressionStart(word string) bool {
	return expressionStartSet[strings.ToUpper(word)]
}
