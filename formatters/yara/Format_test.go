package yara

import "testing"

func TestFormatRule(t *testing.T) {

	input := []byte("rule test {\nmeta:\nauthor = \"x\"\nstrings:\n$a = \"hello\"\ncondition:\n$a\n}\n")
	expected := "rule test {\n\tmeta:\n\t\tauthor = \"x\"\n\tstrings:\n\t\t$a = \"hello\"\n\tcondition:\n\t\t$a\n}\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatComments(t *testing.T) {

	input := []byte("// top\nrule test {\n/* block */\ncondition:\ntrue\n}\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if result != "// top\nrule test {\n\t/* block */\n\tcondition:\n\t\ttrue\n}\n" {
		t.Fatalf("unexpected output:\n%s", result)
	}

}
