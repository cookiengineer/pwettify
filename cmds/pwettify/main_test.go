package main

import "archive/zip"
import "bytes"
import "compress/gzip"
import "encoding/base64"
import "encoding/binary"
import "encoding/hex"
import "strings"
import "testing"
import "unicode/utf16"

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

func TestProcessGzip(t *testing.T) {

	var compressed bytes.Buffer

	writer := gzip.NewWriter(&compressed)
	writer.Write([]byte(`{"a":1}`))
	writer.Close()

	output, err := process("gz", compressed.Bytes(), 0)

	if err != nil {
		t.Fatalf("process returned error: %v", err)
	}

	if string(output) != "{\n\t\"a\": 1\n}" {
		t.Fatalf("unexpected gzip output:\n%s", output)
	}

}

func TestProcessZip(t *testing.T) {

	var compressed bytes.Buffer
	writer := zip.NewWriter(&compressed)

	script, _ := writer.Create("payload.js")
	script.Write([]byte("var x=1;"))

	image, _ := writer.Create("image.png")
	image.Write([]byte{0x00, 0x01, 0x02, 0x03})

	writer.Close()

	output, err := process("zip", compressed.Bytes(), 0)

	if err != nil {
		t.Fatalf("process returned error: %v", err)
	}

	result := string(output)

	if strings.Contains(result, "=== payload.js ===") == false {
		t.Fatalf("script entry header was missing:\n%s", result)
	}

	if strings.Contains(result, "=== image.png ===") == false || strings.Contains(result, "[binary, 4 bytes]") == false {
		t.Fatalf("binary entry summary was missing:\n%s", result)
	}

}

func TestProcessVBE(t *testing.T) {

	encoded, _ := hex.DecodeString("23407E5E4467414141413D3D5C6B6F244B362C4A437F565E474A7141514141413D3D5E237E40")

	output, err := process("vbe", encoded, 0)

	if err != nil {
		t.Fatalf("process returned error: %v", err)
	}

	if string(output) != "MsgBox \"Hello\"\n" {
		t.Fatalf("unexpected VBE output: %q", output)
	}

}

func TestProcessPowerShellEncodedCommand(t *testing.T) {

	command := `Write-Host "hi"`
	units := utf16.Encode([]rune(command))
	raw := make([]byte, len(units)*2)

	for index, unit := range units {
		binary.LittleEndian.PutUint16(raw[index*2:], unit)
	}

	encoded := base64.StdEncoding.EncodeToString(raw)
	input := []byte("powershell.exe -EncodedCommand " + encoded + "\n")

	output, err := process("ps1", input, 0)

	if err != nil {
		t.Fatalf("process returned error: %v", err)
	}

	if strings.Contains(string(output), command) == false {
		t.Fatalf("decoded command was missing:\n%s", output)
	}

}

func TestProcessPDF(t *testing.T) {

	pdf := []byte("%PDF-1.4\n1 0 obj\n<< /S /JavaScript /JS (app.alert\\(\"hello\"\\);) >>\nendobj\n%%EOF\n")

	output, err := process("pdf", pdf, 0)

	if err != nil {
		t.Fatalf("process returned error: %v", err)
	}

	if strings.Contains(string(output), `app.alert("hello");`) == false {
		t.Fatalf("unexpected PDF output:\n%s", output)
	}

}

func TestProcessBase64(t *testing.T) {

	payload := `{"key":"` + strings.Repeat("a", 80) + `"}`
	encoded := []byte(base64.StdEncoding.EncodeToString([]byte(payload)))
	output, err := process("txt", encoded, 0)

	if err != nil {
		t.Fatalf("process returned error: %v", err)
	}

	if strings.Contains(string(output), strings.Repeat("a", 80)) == false {
		t.Fatalf("unexpected base64 output:\n%s", output)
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
