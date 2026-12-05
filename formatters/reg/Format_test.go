package reg

import "encoding/binary"
import "strings"
import "testing"
import "unicode/utf16"

func TestFormatUTF16(t *testing.T) {

	text := "Windows Registry Editor Version 5.00\r\n\r\n[HKEY_CURRENT_USER\\Software\\Test]\r\n\"Name\"=\"value\"\r\n"
	units := utf16.Encode([]rune(text))
	input := make([]byte, 2+len(units)*2)

	input[0] = 0xFF
	input[1] = 0xFE

	for index, unit := range units {
		binary.LittleEndian.PutUint16(input[2+index*2:], unit)
	}

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if strings.Contains(result, "[HKEY_CURRENT_USER\\Software\\Test]") == false {
		t.Fatalf("registry key was lost:\n%s", result)
	}

	if strings.Contains(result, "\"Name\"=\"value\"") == false {
		t.Fatalf("registry value was changed:\n%s", result)
	}

}

func TestFormatHexContinuation(t *testing.T) {

	input := []byte("[HKEY_CURRENT_USER\\Test]\n\"Blob\"=hex:01,02,\\\n  03,04\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if strings.Contains(result, "\"Blob\"=hex:01,02,\\\n\t03,04\n") == false {
		t.Fatalf("hex continuation was changed:\n%s", result)
	}

}
