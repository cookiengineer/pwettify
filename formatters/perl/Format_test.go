package perl

import "testing"

func TestFormatBlocks(t *testing.T) {

	input := []byte("sub f {\nif ($x) {\nprint \"yes\";\n} else {\nprint \"no\";\n}\n}\n")
	expected := "sub f {\n\tif ($x) {\n\t\tprint \"yes\";\n\t} else {\n\t\tprint \"no\";\n\t}\n}\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatOneLine(t *testing.T) {

	input := []byte("sub f { print \"x\"; }\n")
	expected := "sub f { print \"x\"; }\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatComments(t *testing.T) {

	input := []byte("#!/usr/bin/perl\nsub f { # comment\n# inner\n}\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if result != "#!/usr/bin/perl\nsub f { # comment\n\t# inner\n}\n" {
		t.Fatalf("unexpected output:\n%s", result)
	}

}

func TestFormatPOD(t *testing.T) {

	input := []byte("=pod\nthis is pod\n=cut\nprint \"x\";\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if result != "=pod\nthis is pod\n=cut\nprint \"x\";\n" {
		t.Fatalf("unexpected output:\n%s", result)
	}

}
