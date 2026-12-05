package vbscript

import "testing"

func TestFormatBlocks(t *testing.T) {

	input := []byte("if x then\nmsgbox \"yes\"\nelse\nmsgbox \"no\"\nend if\n")
	expected := "if x then\n\tmsgbox \"yes\"\nelse\n\tmsgbox \"no\"\nend if\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatSubAndLoop(t *testing.T) {

	input := []byte("Sub Foo()\nMsgBox \"x\"\nFor i = 1 To 10\nMsgBox i\nNext\nEnd Sub\n")
	expected := "Sub Foo()\n\tMsgBox \"x\"\n\tFor i = 1 To 10\n\t\tMsgBox i\n\tNext\nEnd Sub\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatSingleLineIf(t *testing.T) {

	input := []byte("If x Then MsgBox \"yes\"\nMsgBox \"after\"\n")
	expected := "If x Then MsgBox \"yes\"\nMsgBox \"after\"\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatColonStatementsAndLabel(t *testing.T) {

	input := []byte("MyLabel: MsgBox \"a\": MsgBox \"b\"\n")
	expected := "MyLabel:\nMsgBox \"a\"\nMsgBox \"b\"\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatPreservesComments(t *testing.T) {

	input := []byte("' top\nIf x Then\n' inner\nMsgBox \"x\" ' inline\nEnd If\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if result != "' top\nIf x Then\n\t' inner\n\tMsgBox \"x\" ' inline\nEnd If\n" {
		t.Fatalf("unexpected output:\n%s", result)
	}

}

func TestFormatLineContinuation(t *testing.T) {

	input := []byte("If x = 1 _\nAnd y = 2 Then\nMsgBox \"x\"\nEnd If\n")
	expected := "If x = 1 And y = 2 Then\n\tMsgBox \"x\"\nEnd If\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}
