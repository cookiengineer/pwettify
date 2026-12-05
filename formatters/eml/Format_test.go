package eml

import "strings"
import "testing"

func TestFormatPlain(t *testing.T) {

	input := []byte("From: a@example.com\nTo: b@example.com\nSubject: Test\nMIME-Version: 1.0\nContent-Type: text/plain\n\nhello\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if strings.Contains(result, "From: a@example.com") == false || strings.Contains(result, "Subject: Test") == false {
		t.Fatalf("headers were lost:\n%s", result)
	}

	if strings.Contains(result, "hello") == false {
		t.Fatalf("body was lost:\n%s", result)
	}

}

func TestFormatMultipartBase64(t *testing.T) {

	input := []byte("From: a@example.com\nMIME-Version: 1.0\nContent-Type: multipart/mixed; boundary=\"abc\"\n\n" +
		"--abc\nContent-Type: text/plain\nContent-Transfer-Encoding: base64\n\naGVsbG8=\n" +
		"--abc\nContent-Type: application/octet-stream\nContent-Transfer-Encoding: base64\n\nAAE=\n" +
		"--abc--\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if strings.Contains(result, "hello") == false {
		t.Fatalf("base64 text part was not decoded:\n%s", result)
	}

	if strings.Contains(result, "[binary, 2 bytes, application/octet-stream]") == false {
		t.Fatalf("binary part summary was missing:\n%s", result)
	}

}
