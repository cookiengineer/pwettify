package ini

type lineKind int

const (
	lineBlank lineKind = iota
	lineComment
	lineSection
	lineKeyValue
	lineBare
	lineContinuation
)

type line struct {
	kind             lineKind
	text             string
	section          string
	key              string
	value            string
	separator        string
	inlineComment    string
	hasInlineComment bool
}
