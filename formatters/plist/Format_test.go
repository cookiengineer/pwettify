package plist

import "howett.net/plist"
import "strings"
import "testing"

func TestFormatXMLPlist(t *testing.T) {

	input := []byte(`<?xml version="1.0"?><plist version="1.0"><dict><key>Name</key><string>Test</string></dict></plist>`)

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if strings.Contains(string(output), "<key>Name</key>") == false {
		t.Fatalf("plist key was lost:\n%s", output)
	}

}

func TestFormatBinaryPlist(t *testing.T) {

	input, err := plist.Marshal(map[string]interface{}{"Name": "Test"}, plist.BinaryFormat)

	if err != nil {
		t.Fatalf("could not create binary plist: %v", err)
	}

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if strings.Contains(result, "<key>Name</key>") == false || strings.Contains(result, "<string>Test</string>") == false {
		t.Fatalf("binary plist was not converted:\n%s", result)
	}

}
