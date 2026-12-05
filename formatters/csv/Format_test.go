package csv

import "encoding/csv"
import "strings"
import "testing"

func TestFormatAlignsColumns(t *testing.T) {

	input := []byte("name,age\nAlice,30\nBob,4\n")
	expected := "name ,age\nAlice,30\nBob  ,4\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatPreservesFields(t *testing.T) {

	input := []byte("name,note\nAlice,\"hello, world\"\nBob,line one\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	before := parseRecords(t, input, ',')
	after := parseRecords(t, output, ',')

	if len(before) != len(after) {
		t.Fatalf("record count changed: %d -> %d", len(before), len(after))
	}

	for record := range before {
		for field := range before[record] {
			if strings.TrimSpace(before[record][field]) != strings.TrimSpace(after[record][field]) {
				t.Fatalf("field changed: %q -> %q", before[record][field], after[record][field])
			}
		}
	}

}

func TestFormatDetectsSemicolon(t *testing.T) {

	input := []byte("name;age\nAlice;30\nBob;4\n")
	expected := "name ;age\nAlice;30\nBob  ;4\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatQuotedDelimiter(t *testing.T) {

	input := []byte("a,\"b,c\"\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	records := parseRecords(t, output, ',')

	if len(records) != 1 || records[0][1] != "b,c" {
		t.Fatalf("quoted field was not preserved: %#v", records)
	}

}

func TestFormatRejectsUnterminatedQuote(t *testing.T) {

	input := []byte("a,\"unterminated\n")

	if _, err := Format(input); err == nil {
		t.Fatalf("expected an error for an unterminated quote")
	}

}

func TestSupports(t *testing.T) {

	tests := []struct {
		name   string
		input  string
		result bool
	}{
		{"comma", "a,b\n1,2\n", true},
		{"semicolon", "a;b\n1;2\n", true},
		{"tab", "a\tb\n1\t2\n", true},
		{"json", `{"a":1}`, false},
		{"xml", "<?xml version=\"1.0\"?><a/>", false},
		{"single column", "a\nb\n", false},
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

func parseRecords(t *testing.T, buffer []byte, delimiter rune) [][]string {

	t.Helper()

	reader := csv.NewReader(strings.NewReader(string(buffer)))
	reader.Comma = delimiter
	reader.FieldsPerRecord = -1

	records, err := reader.ReadAll()

	if err != nil {
		t.Fatalf("could not parse CSV: %v", err)
	}

	return records

}
