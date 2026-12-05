package main

import "testing"

func TestExtensionOf(t *testing.T) {

	tests := []struct {
		file      string
		extension string
	}{
		{"/tmp/file.JSON", "json"},
		{"/tmp/archive.tar.gz", "gz"},
		{"/tmp/with.dots/file", ""},
		{".env", "env"},
		{"Dockerfile", ""},
	}

	for _, test := range tests {

		if extension := extensionOf(test.file); extension != test.extension {
			t.Fatalf("extensionOf(%q) = %q, expected %q", test.file, extension, test.extension)
		}

	}

}

func TestFormatBufferKnownExtension(t *testing.T) {

	output, err := formatBuffer("json", []byte(`{"a":1}`))

	if err != nil {
		t.Fatalf("formatBuffer returned error: %v", err)
	}

	if string(output) != "{\n\t\"a\": 1\n}" {
		t.Fatalf("unexpected output:\n%s", output)
	}

}

func TestFormatBufferDetectsUnknownExtension(t *testing.T) {

	output, err := formatBuffer("txt", []byte(`{"a":1}`))

	if err != nil {
		t.Fatalf("formatBuffer returned error: %v", err)
	}

	if string(output) != "{\n\t\"a\": 1\n}" {
		t.Fatalf("unexpected output:\n%s", output)
	}

}

func TestFormatBufferManifestCandidates(t *testing.T) {

	jsonOutput, err := formatBuffer("manifest", []byte(`{"name":"app"}`))

	if err != nil {
		t.Fatalf("formatBuffer returned error for JSON manifest: %v", err)
	}

	if string(jsonOutput) != "{\n\t\"name\": \"app\"\n}" {
		t.Fatalf("unexpected JSON manifest output:\n%s", jsonOutput)
	}

	xmlOutput, err := formatBuffer("manifest", []byte(`<?xml version="1.0"?><manifest/>`))

	if err != nil {
		t.Fatalf("formatBuffer returned error for XML manifest: %v", err)
	}

	if string(xmlOutput) == "" {
		t.Fatalf("XML manifest produced no output")
	}

}

func TestFormatBufferConfigCandidates(t *testing.T) {

	xmlOutput, err := formatBuffer("config", []byte(`<?xml version="1.0"?><config/>`))

	if err != nil {
		t.Fatalf("formatBuffer returned error for XML config: %v", err)
	}

	if string(xmlOutput) == "" {
		t.Fatalf("XML config produced no output")
	}

	iniOutput, err := formatBuffer("config", []byte("[server]\nhost=localhost\n"))

	if err != nil {
		t.Fatalf("formatBuffer returned error for INI config: %v", err)
	}

	if string(iniOutput) != "[server]\nhost = localhost\n" {
		t.Fatalf("unexpected INI config output:\n%s", iniOutput)
	}

}

func TestFormatBufferMalformedCandidatePassesThrough(t *testing.T) {

	input := []byte(`<?xml version="1.0"?><config>`)

	output, err := formatBuffer("config", input)

	if err == nil {
		t.Fatalf("expected an error for malformed XML")
	}

	if string(output) != string(input) {
		t.Fatalf("input was not passed through unchanged:\n%s", output)
	}

}

func TestFormatBufferManifestWithoutDeclaration(t *testing.T) {

	input := []byte(`<manifest><name>app</name></manifest>`)

	output, err := formatBuffer("manifest", input)

	if err != nil {
		t.Fatalf("formatBuffer returned error: %v", err)
	}

	if string(output) == "" {
		t.Fatalf("XML manifest without declaration produced no output")
	}

}

func TestFormatBufferInvalidPassesThrough(t *testing.T) {

	input := []byte(`{"a":`)

	output, err := formatBuffer("json", input)

	if err == nil {
		t.Fatalf("expected an error for invalid JSON")
	}

	if string(output) != string(input) {
		t.Fatalf("input was not passed through unchanged:\n%s", output)
	}

}

func TestFormatBufferUnsupportedPassesThrough(t *testing.T) {

	input := []byte("plain text\n")

	output, err := formatBuffer("xyz", input)

	if err == nil {
		t.Fatalf("expected an error for an unsupported extension")
	}

	if string(output) != string(input) {
		t.Fatalf("input was not passed through unchanged:\n%s", output)
	}

}
