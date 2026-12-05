package jsonl

import "testing"

func TestFormat(t *testing.T) {

	input := []byte("{\"a\":1}\n{\"b\":2}\n")
	expected := "{\n\t\"a\": 1\n}\n{\n\t\"b\": 2\n}\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatRejectsInvalidLine(t *testing.T) {

	input := []byte("{\"a\":1}\nnot json\n")

	if _, err := Format(input); err == nil {
		t.Fatalf("expected an error for an invalid JSON line")
	}

}

func TestSupports(t *testing.T) {

	tests := []struct {
		name   string
		input  string
		result bool
	}{
		{"objects", "{\"a\":1}\n{\"b\":2}\n", true},
		{"values", "1\n2\n", true},
		{"single object", `{"a":1}`, false},
		{"invalid", "{\"a\":1}\nnot json\n", false},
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
