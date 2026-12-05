package python

import "testing"

func TestFormatFunction(t *testing.T) {

	input := []byte("def f(a,b):\n    if a==1:\n        return {\"x\":1}\n    return a+1\n")
	expected := "def f(a, b):\n\tif a == 1:\n\t\treturn {\"x\":1}\n\treturn a + 1\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatTwoSpaceIndent(t *testing.T) {

	input := []byte("if x:\n  print(x)\n")
	expected := "if x:\n\tprint(x)\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatSemicolons(t *testing.T) {

	input := []byte("x=1;y=2\n")
	expected := "x = 1\ny = 2\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatComments(t *testing.T) {

	input := []byte("# top\nx=1 # inline\n")
	expected := "# top\nx = 1 # inline\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatUnary(t *testing.T) {

	input := []byte("x=-1\ny=a*-b\n")
	expected := "x = -1\ny = a * -b\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatTripleString(t *testing.T) {

	input := []byte("def f():\n    \"\"\"doc\n    text\n    \"\"\"\n    return 1\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if result != "def f():\n\t\"\"\"doc\n    text\n    \"\"\"\n\treturn 1\n" {
		t.Fatalf("unexpected output:\n%s", result)
	}

}
