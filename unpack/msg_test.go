package unpack

import "encoding/binary"
import "strings"
import "testing"
import "unicode/utf16"

func TestFormatMSGStreams(t *testing.T) {

	streams := map[string][]byte{
		"__substg1.0_0037001f": msgUTF16("Test Subject"),
		"__substg1.0_1000001f": msgUTF16("Hello\r\nWorld"),
		"__substg1.0_0c1a001f": msgUTF16("Sender"),
		"__substg1.0_0c1f001f": msgUTF16("sender@example.com"),
		"__substg1.0_0e04001f": msgUTF16("recipient@example.com"),
	}

	output, ok := formatMSGStreams(streams)

	if ok == false {
		t.Fatalf("MSG properties were not detected")
	}

	result := string(output)

	if strings.Contains(result, "Subject: Test Subject") == false {
		t.Fatalf("subject was lost:\n%s", result)
	}

	if strings.Contains(result, "From: Sender <sender@example.com>") == false {
		t.Fatalf("sender was lost:\n%s", result)
	}

	if strings.Contains(result, "Hello\nWorld") == false {
		t.Fatalf("body was lost:\n%s", result)
	}

}

func msgUTF16(value string) []byte {

	units := utf16.Encode([]rune(value))
	data := make([]byte, len(units)*2)

	for index, unit := range units {
		binary.LittleEndian.PutUint16(data[index*2:], unit)
	}

	return data

}
