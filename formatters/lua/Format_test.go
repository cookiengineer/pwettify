package lua

import "testing"

func TestFormatFunction(t *testing.T) {

	input := []byte("local function f(a,b)\nif a==1 then\nreturn a+1\nelse\nreturn b\nend\nend\n")
	expected := "local function f(a, b)\n\tif a == 1 then\n\t\treturn a + 1\n\telse\n\t\treturn b\n\tend\nend\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatMinified(t *testing.T) {

	input := []byte("if a then return 1 else return 2 end\n")
	expected := "if a then\n\treturn 1\nelse\n\treturn 2\nend\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatRepeatUntil(t *testing.T) {

	input := []byte("repeat x=x+1 until x>10\n")
	expected := "repeat\n\tx = x + 1\nuntil x > 10\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatLongStringAndComment(t *testing.T) {

	input := []byte("local s = [[\nhello\nworld\n]]\n-- comment\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if result != "local s = [[\nhello\nworld\n]]\n-- comment\n" {
		t.Fatalf("unexpected output:\n%s", result)
	}

}

func TestFormatOperators(t *testing.T) {

	input := []byte("local a=#t\nlocal b=a..t\nlocal c=...\n")
	expected := "local a = #t\nlocal b = a .. t\nlocal c = ...\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}
