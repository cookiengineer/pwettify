package batch

import "testing"

func TestFormatBlocks(t *testing.T) {

	input := []byte("@echo off\nif exist x (\necho yes\n) else (\necho no\n)\n")
	expected := "@echo off\nif exist x (\n\techo yes\n) else (\n\techo no\n)\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatLabelsAndComments(t *testing.T) {

	input := []byte(":start\nREM comment\n:: another\ngoto :start\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if result != ":start\nREM comment\n:: another\ngoto :start\n" {
		t.Fatalf("unexpected output:\n%s", result)
	}

}

func TestFormatNestedBlocks(t *testing.T) {

	input := []byte("for %%a in (*.txt) do (\nif exist \"%%a\" (\necho %%a\n)\n)\n")
	expected := "for %%a in (*.txt) do (\n\tif exist \"%%a\" (\n\t\techo %%a\n\t)\n)\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}
