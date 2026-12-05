package php

import "strings"
import "testing"

func TestFormat(t *testing.T) {

	input := []byte("<?php\nfunction f($a) {\nif ($a == 1) {\nreturn $a + 1;\n} else {\nreturn $a - 1;\n}\n}\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	t.Logf("output:\n%s", output)

	if strings.Contains(string(output), "function f($a)") == false {
		t.Fatalf("function was lost:\n%s", output)
	}

}

func TestFormatPreservesComments(t *testing.T) {

	input := []byte("<?php\n// comment\nfunction f() {\n/* block */\nreturn 1;\n}\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if strings.Contains(result, "// comment") == false || strings.Contains(result, "/* block */") == false {
		t.Fatalf("comments were lost:\n%s", result)
	}

}

func TestFormatIdempotent(t *testing.T) {

	input := []byte("<?php\nfunction f($a) {\nreturn $a + 1;\n}\n")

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
