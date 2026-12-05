package ini

import "strings"
import "testing"

func TestFormatAlignsKeys(t *testing.T) {

	input := []byte("; top\n[server]\nhost=localhost\nlong_key = 1 ; inline\n\n[client]\na=1\n")
	expected := "; top\n[server]\nhost     = localhost\nlong_key = 1 ; inline\n\n[client]\na = 1\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatPreservesComments(t *testing.T) {

	input := []byte("# comment\nkey=value ; inline\n\n; another\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if strings.Contains(result, "# comment") == false {
		t.Fatalf("hash comment was lost:\n%s", result)
	}

	if strings.Contains(result, "; inline") == false {
		t.Fatalf("inline comment was lost:\n%s", result)
	}

	if strings.Contains(result, "; another") == false {
		t.Fatalf("trailing comment was lost:\n%s", result)
	}

}

func TestFormatPreservesContinuation(t *testing.T) {

	input := []byte("key = first\n\tsecond\n\tthird\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if strings.Contains(string(output), "\tsecond") == false || strings.Contains(string(output), "\tthird") == false {
		t.Fatalf("continuation lines were lost:\n%s", output)
	}

}

func TestFormatIdempotent(t *testing.T) {

	input := []byte("[server]\nhost=localhost\nlong_key=1\n")

	first, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	second, err := Format(first)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(first) != string(second) {
		t.Fatalf("formatting is not idempotent:\n%s\n%s", first, second)
	}

}

func TestSupports(t *testing.T) {

	tests := []struct {
		name   string
		input  string
		result bool
	}{
		{"sections", "[server]\nhost=localhost\n", true},
		{"key values", "a=1\nb=2\n", true},
		{"yaml", "a: 1\nb: 2\n", false},
		{"json", `{"a":1}`, false},
		{"prose", "hello\nworld\n", false},
		{"empty", "", false},
	}

	for _, test := range tests {

		t.Run(test.name, func(t *testing.T) {
			if result := Supports([]byte(test.input)); result != test.result {
				t.Fatalf("Supports returned %t, expected %t", result, test.result)
			}
		})

	}

}
