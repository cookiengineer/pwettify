package sql

type tokenKind int

const (
	tokenWord tokenKind = iota
	tokenNumber
	tokenString
	tokenQuotedIdentifier
	tokenComment
	tokenOperator
	tokenPunctuation
	tokenParameter
)

type token struct {
	kind tokenKind
	text string
}
