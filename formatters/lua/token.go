package lua

type tokenKind int

const (
	tokenWord tokenKind = iota
	tokenNumber
	tokenString
	tokenComment
	tokenOperator
	tokenPunctuation
	tokenNewline
)

type token struct {
	kind tokenKind
	text string
}
