package powershell

type tokenKind int

const (
	tokenWord tokenKind = iota
	tokenVariable
	tokenNumber
	tokenString
	tokenHereString
	tokenComment
	tokenOperator
	tokenPunctuation
	tokenNewline
	tokenSpace
)

type token struct {
	kind tokenKind
	text string
}
