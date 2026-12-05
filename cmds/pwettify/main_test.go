package main

import "archive/tar"
import "archive/zip"
import "bytes"
import "compress/gzip"
import "encoding/base64"
import "encoding/binary"
import "encoding/hex"
import "io"
import "os"
import "path/filepath"
import "strings"
import "testing"
import "unicode/utf16"
import "pwettify/unpack"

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

func TestFormatBufferMalformedCandidate(t *testing.T) {

	input := []byte(`<?xml version="1.0"?><config>`)

	output, err := formatBuffer("config", input)

	if err != nil {
		t.Fatalf("formatBuffer returned error: %v", err)
	}

	if strings.Contains(string(output), "<config>") == false {
		t.Fatalf("XML content was lost:\n%s", output)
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

func TestContainerDirName(t *testing.T) {

	tests := map[string]string{
		"foo.bar.what.ever.zip": "foo_bar_what_ever_zip_pwettified",
		"sample.tar.gz":         "sample_tar_gz_pwettified",
		"plain":                 "plain_pwettified",
	}

	for input, expected := range tests {
		if result := containerDirName(input); result != expected {
			t.Fatalf("containerDirName(%q) = %q, expected %q", input, result, expected)
		}
	}

}

func TestPwettifiedFileName(t *testing.T) {

	tests := []struct {
		input     string
		extension string
		expected  string
	}{
		{"foo.bar.what.ever.xml", "xml", "foo.bar.what.ever_pwettified.xml"},
		{"data.json.gz", "json", "data_pwettified.json"},
		{"foo.bar.what.ever.gz", "xml", "foo.bar.what.ever_pwettified.xml"},
		{"foo.vbe", "vbs", "foo_pwettified.vbs"},
		{"script", "txt", "script_pwettified.txt"},
	}

	for _, test := range tests {
		if result := pwettifiedFileName(test.input, test.extension); result != test.expected {
			t.Fatalf("pwettifiedFileName(%q, %q) = %q, expected %q", test.input, test.extension, result, test.expected)
		}
	}

}

func TestContentExtension(t *testing.T) {

	if result := contentExtension("txt", []byte(`{"a":1}`), false); result != "txt" {
		t.Fatalf("unexpected plain extension: %q", result)
	}

	if result := contentExtension("gz", []byte(`{"a":1}`), true); result != "json" {
		t.Fatalf("unexpected JSON extension: %q", result)
	}

	if result := contentExtension("b64", []byte("plain text\n"), true); result != "txt" {
		t.Fatalf("unexpected text extension: %q", result)
	}

	if result := contentExtension("vbs", []byte("MsgBox \"x\"\n"), true); result != "vbs" {
		t.Fatalf("unexpected VBScript extension: %q", result)
	}

}

func TestSafeJoin(t *testing.T) {

	root := t.TempDir()

	joined, err := safeJoin(root, "a/b.txt")

	if err != nil {
		t.Fatalf("safeJoin returned error: %v", err)
	}

	if joined != filepath.Join(root, "a", "b.txt") {
		t.Fatalf("unexpected join: %q", joined)
	}

	for _, name := range []string{"../evil", "/absolute", "C:/evil", "a/../../evil"} {
		if _, err := safeJoin(root, name); err == nil {
			t.Fatalf("expected an error for unsafe path %q", name)
		}
	}

}

func TestFormatFileContainerError(t *testing.T) {

	cwd := t.TempDir()
	path := filepath.Join(cwd, "sample.zip")

	writeTestFile(t, path, makeZipBytes(t, zipEntry{"a.txt", []byte("hello\n")}))

	_, err := formatFile(path)

	if err == nil {
		t.Fatalf("expected a container error")
	}

	if strings.Contains(err.Error(), "Use: pwettify unwrap") == false {
		t.Fatalf("container error did not suggest unwrap: %v", err)
	}

}

func TestFormatFileGzipText(t *testing.T) {

	cwd := t.TempDir()
	path := filepath.Join(cwd, "data.json.gz")

	writeTestFile(t, path, makeGzipBytes(t, []byte(`{"a":1}`)))

	output, err := formatFile(path)

	if err != nil {
		t.Fatalf("formatFile returned error: %v", err)
	}

	if string(output) != "{\n\t\"a\": 1\n}" {
		t.Fatalf("unexpected output:\n%s", output)
	}

}

func TestUnwrapPlainText(t *testing.T) {

	cwd := t.TempDir()
	input := filepath.Join(cwd, "foo.bar.what.ever.xml")

	writeTestFile(t, input, []byte(`<?xml version="1.0"?><root><a>text</a></root>`))

	target, err := unwrapFile(input, unwrapOptions{
		cwd:    cwd,
		stdin:  strings.NewReader(""),
		stderr: io.Discard,
	})

	if err != nil {
		t.Fatalf("unwrapFile returned error: %v", err)
	}

	expected := filepath.Join(cwd, "foo.bar.what.ever_pwettified.xml")

	if target != expected {
		t.Fatalf("unexpected target: %q, expected %q", target, expected)
	}

	data, err := os.ReadFile(target)

	if err != nil {
		t.Fatalf("could not read output: %v", err)
	}

	if strings.Contains(string(data), "<a>text</a>") == false {
		t.Fatalf("unexpected output:\n%s", data)
	}

}

func TestUnwrapGzipNaming(t *testing.T) {

	cwd := t.TempDir()
	input := filepath.Join(cwd, "data.json.gz")

	writeTestFile(t, input, makeGzipBytes(t, []byte(`{"a":1}`)))

	target, err := unwrapFile(input, unwrapOptions{
		cwd:       cwd,
		overwrite: true,
		stdin:     strings.NewReader(""),
		stderr:    io.Discard,
	})

	if err != nil {
		t.Fatalf("unwrapFile returned error: %v", err)
	}

	expected := filepath.Join(cwd, "data_pwettified.json")

	if target != expected {
		t.Fatalf("unexpected target: %q, expected %q", target, expected)
	}

	data, err := os.ReadFile(target)

	if err != nil {
		t.Fatalf("could not read output: %v", err)
	}

	if strings.Contains(string(data), `"a": 1`) == false {
		t.Fatalf("unexpected output:\n%s", data)
	}

}

func TestUnwrapZipLayout(t *testing.T) {

	cwd := t.TempDir()
	input := filepath.Join(cwd, "sample.zip")

	inner := makeZipBytes(t, zipEntry{"child.txt", []byte("x=1\ny=2\n")})
	outer := makeZipBytes(t,
		zipEntry{"dir/config.ini", []byte("a=1\nb=2\n")},
		zipEntry{"binary.bin", []byte{0, 1, 2, 3}},
		zipEntry{"inner.zip", inner},
	)

	writeTestFile(t, input, outer)

	target, err := unwrapFile(input, unwrapOptions{
		cwd:       cwd,
		overwrite: true,
		stdin:     strings.NewReader(""),
		stderr:    io.Discard,
	})

	if err != nil {
		t.Fatalf("unwrapFile returned error: %v", err)
	}

	if target != filepath.Join(cwd, "sample_zip_pwettified") {
		t.Fatalf("unexpected target: %q", target)
	}

	config, err := os.ReadFile(filepath.Join(target, "dir", "config.ini"))

	if err != nil {
		t.Fatalf("could not read config: %v", err)
	}

	if string(config) != "a = 1\nb = 2\n" {
		t.Fatalf("unexpected config output:\n%s", config)
	}

	binaryData, err := os.ReadFile(filepath.Join(target, "binary.bin"))

	if err != nil {
		t.Fatalf("could not read binary: %v", err)
	}

	if bytes.Equal(binaryData, []byte{0, 1, 2, 3}) == false {
		t.Fatalf("binary entry was changed: %v", binaryData)
	}

	rawInner, err := os.ReadFile(filepath.Join(target, "inner.zip"))

	if err != nil {
		t.Fatalf("could not read raw nested archive: %v", err)
	}

	if bytes.Equal(rawInner, inner) == false {
		t.Fatalf("raw nested archive was changed")
	}

	child, err := os.ReadFile(filepath.Join(target, "inner_zip_pwettified", "child.txt"))

	if err != nil {
		t.Fatalf("could not read nested child: %v", err)
	}

	if string(child) != "x = 1\ny = 2\n" {
		t.Fatalf("unexpected nested output:\n%s", child)
	}

}

func TestUnwrapOverwritePrompt(t *testing.T) {

	cwd := t.TempDir()
	input := filepath.Join(cwd, "foo.xml")
	target := filepath.Join(cwd, "foo_pwettified.xml")

	writeTestFile(t, input, []byte(`<root><a>new</a></root>`))
	writeTestFile(t, target, []byte("old"))

	_, err := unwrapFile(input, unwrapOptions{
		cwd:         cwd,
		interactive: true,
		stdin:       strings.NewReader("n\n"),
		stderr:      io.Discard,
	})

	if err == nil {
		t.Fatalf("expected cancellation")
	}

	old, _ := os.ReadFile(target)

	if string(old) != "old" {
		t.Fatalf("target was overwritten after cancellation")
	}

	_, err = unwrapFile(input, unwrapOptions{
		cwd:         cwd,
		interactive: true,
		stdin:       strings.NewReader("\n"),
		stderr:      io.Discard,
	})

	if err != nil {
		t.Fatalf("unwrapFile returned error after confirmation: %v", err)
	}

	updated, _ := os.ReadFile(target)

	if strings.Contains(string(updated), "<a>new</a>") == false {
		t.Fatalf("target was not overwritten:\n%s", updated)
	}

}

func TestUnwrapNonInteractiveRefuses(t *testing.T) {

	cwd := t.TempDir()
	input := filepath.Join(cwd, "foo.xml")
	target := filepath.Join(cwd, "foo_pwettified.xml")

	writeTestFile(t, input, []byte(`<root/>`))
	writeTestFile(t, target, []byte("old"))

	_, err := unwrapFile(input, unwrapOptions{
		cwd:    cwd,
		stdin:  strings.NewReader(""),
		stderr: io.Discard,
	})

	if err == nil || strings.Contains(err.Error(), "--overwrite") == false {
		t.Fatalf("expected non-interactive overwrite error, got %v", err)
	}

}

func TestWriteVBAModules(t *testing.T) {

	directory := t.TempDir()

	err := writeVBAModules(directory, []unpack.VBAModule{
		{Name: "Module1", Source: "Sub Test()\nMsgBox \"x\"\nEnd Sub\n"},
	}, 0)

	if err != nil {
		t.Fatalf("writeVBAModules returned error: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(directory, "Module1.vbs"))

	if err != nil {
		t.Fatalf("could not read module: %v", err)
	}

	result := string(data)

	if strings.Contains(result, "Sub Test()") == false || strings.Contains(result, "MsgBox \"x\"") == false {
		t.Fatalf("unexpected module output:\n%s", result)
	}

}

type zipEntry struct {
	name string
	data []byte
}

func makeZipBytes(t *testing.T, entries ...zipEntry) []byte {

	t.Helper()

	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)

	for _, entry := range entries {

		file, err := writer.Create(entry.name)

		if err != nil {
			t.Fatalf("could not create zip entry: %v", err)
		}

		file.Write(entry.data)

	}

	if err := writer.Close(); err != nil {
		t.Fatalf("could not close zip writer: %v", err)
	}

	return buffer.Bytes()

}

func makeGzipBytes(t *testing.T, data []byte) []byte {

	t.Helper()

	var buffer bytes.Buffer
	writer := gzip.NewWriter(&buffer)
	writer.Write(data)
	writer.Close()

	return buffer.Bytes()

}

func makeTarBytes(t *testing.T, data []byte) []byte {

	t.Helper()

	var buffer bytes.Buffer
	writer := tar.NewWriter(&buffer)
	header := &tar.Header{Name: "a.txt", Mode: 0644, Size: int64(len(data)), Typeflag: tar.TypeReg}

	if err := writer.WriteHeader(header); err != nil {
		t.Fatalf("could not write tar header: %v", err)
	}

	writer.Write(data)
	writer.Close()

	return buffer.Bytes()

}

func writeTestFile(t *testing.T, path string, data []byte) {

	t.Helper()

	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("could not write %s: %v", path, err)
	}

}

func TestUnwrapBase64Naming(t *testing.T) {

	cwd := t.TempDir()
	input := filepath.Join(cwd, "sample.b64")

	writeTestFile(t, input, []byte(base64.StdEncoding.EncodeToString([]byte(`{"a":1}`))))

	target, err := unwrapFile(input, unwrapOptions{
		cwd:       cwd,
		overwrite: true,
		stdin:     strings.NewReader(""),
		stderr:    io.Discard,
	})

	if err != nil {
		t.Fatalf("unwrapFile returned error: %v", err)
	}

	expected := filepath.Join(cwd, "sample_pwettified.json")

	if target != expected {
		t.Fatalf("unexpected target: %q, expected %q", target, expected)
	}

	data, err := os.ReadFile(expected)

	if err != nil {
		t.Fatalf("could not read output: %v", err)
	}

	if strings.Contains(string(data), `"a": 1`) == false {
		t.Fatalf("unexpected output:\n%s", data)
	}

}

func TestFormatFileBase64(t *testing.T) {

	cwd := t.TempDir()
	path := filepath.Join(cwd, "sample.b64")

	writeTestFile(t, path, []byte(base64.StdEncoding.EncodeToString([]byte(`{"a":1}`))))

	output, err := formatFile(path)

	if err != nil {
		t.Fatalf("formatFile returned error: %v", err)
	}

	if strings.Contains(string(output), `"a": 1`) == false {
		t.Fatalf("unexpected output:\n%s", output)
	}

}
