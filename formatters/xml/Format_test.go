package xml

import "strings"
import "testing"

func TestFormatPreservesComments(t *testing.T) {

	input := []byte(`<?xml version="1.0"?><root><!-- hi --><a>text</a></root>`)

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if strings.Contains(result, "<!-- hi -->") == false {
		t.Fatalf("comment was lost:\n%s", result)
	}

	if strings.Contains(result, "<a>text</a>") == false {
		t.Fatalf("element content was changed:\n%s", result)
	}

}

func TestFormatRejectsInvalidXML(t *testing.T) {

	if _, err := Format([]byte("<root>")); err == nil {
		t.Fatalf("expected an error for invalid XML")
	}

}
