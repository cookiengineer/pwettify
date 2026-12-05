package ruby

import "testing"

func TestFormatBlocks(t *testing.T) {

	input := []byte("def f(x)\nif x\nputs x\nelse\nputs \"no\"\nend\nend\n")
	expected := "def f(x)\n\tif x\n\t\tputs x\n\telse\n\t\tputs \"no\"\n\tend\nend\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatDoBlock(t *testing.T) {

	input := []byte("items.each do |x|\nputs x\nend\n")
	expected := "items.each do |x|\n\tputs x\nend\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatOneLine(t *testing.T) {

	input := []byte("if x then y end\nputs \"after\"\n")
	expected := "if x then y end\nputs \"after\"\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatComments(t *testing.T) {

	input := []byte("# top\ndef f\n# inner\nend\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if result != "# top\ndef f\n\t# inner\nend\n" {
		t.Fatalf("unexpected output:\n%s", result)
	}

}
