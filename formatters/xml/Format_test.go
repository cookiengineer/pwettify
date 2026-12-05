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

func TestFormatPreservesNamespaces(t *testing.T) {

	input := []byte(`<?xml version="1.0"?><workbook xmlns="urn:main" xmlns:r="urn:rel"><sheet r:id="rId1"/></workbook>`)

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if strings.Count(result, "xmlns=") != 1 {
		t.Fatalf("namespace declaration was duplicated:\n%s", result)
	}

	if strings.Contains(result, `xmlns:r="urn:rel"`) == false {
		t.Fatalf("namespace prefix was lost:\n%s", result)
	}

}

func TestFormatCDATAAndDeclaration(t *testing.T) {

	input := []byte(`<?xml version="1.0"?><!DOCTYPE root><root><![CDATA[<raw>]]></root>`)

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if strings.Contains(result, "<!DOCTYPE root>") == false || strings.Contains(result, "<![CDATA[<raw>]]>") == false {
		t.Fatalf("declaration or CDATA was lost:\n%s", result)
	}

}

func TestFormatPreservesWhitespaceText(t *testing.T) {

	input := []byte(`<?xml version="1.0"?><root><t xml:space="preserve"> text </t></root>`)

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if strings.Contains(string(output), `<t xml:space="preserve"> text </t>`) == false {
		t.Fatalf("whitespace text was changed:\n%s", output)
	}

}
