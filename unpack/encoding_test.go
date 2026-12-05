package unpack

import "encoding/base64"
import "encoding/binary"
import "encoding/hex"
import "strings"
import "testing"
import "unicode/utf16"

func TestDecodeUTF16(t *testing.T) {

	text := "hello world\n"
	units := utf16.Encode([]rune(text))
	input := make([]byte, 2+len(units)*2)

	input[0] = 0xFF
	input[1] = 0xFE

	for index, unit := range units {
		binary.LittleEndian.PutUint16(input[2+index*2:], unit)
	}

	output, _, err := decodeUTF16(input)

	if err != nil {
		t.Fatalf("decodeUTF16 returned error: %v", err)
	}

	if string(output) != text {
		t.Fatalf("unexpected UTF-16 output: %q", output)
	}

}

func TestDecodeBase64(t *testing.T) {

	text := strings.Repeat("hello world\n", 20)
	encoded := []byte(base64.StdEncoding.EncodeToString([]byte(text)))

	if detectBase64(encoded) == false {
		t.Fatalf("base64 data was not detected")
	}

	output, _, err := decodeBase64(encoded)

	if err != nil {
		t.Fatalf("decodeBase64 returned error: %v", err)
	}

	if string(output) != text {
		t.Fatalf("unexpected base64 output: %q", output)
	}

}

func TestDecodeHex(t *testing.T) {

	text := strings.Repeat("hello world\n", 20)
	encoded := []byte(hex.EncodeToString([]byte(text)))

	if detectHex(encoded) == false {
		t.Fatalf("hex data was not detected")
	}

	output, _, err := decodeHex(encoded)

	if err != nil {
		t.Fatalf("decodeHex returned error: %v", err)
	}

	if string(output) != text {
		t.Fatalf("unexpected hex output: %q", output)
	}

}

func TestShortBase64NotDetected(t *testing.T) {

	if detectBase64([]byte("aGVsbG8=")) {
		t.Fatalf("short base64 was detected")
	}

}

func TestLooksText(t *testing.T) {

	if LooksText([]byte("hello\nworld\n")) == false {
		t.Fatalf("text was not detected as text")
	}

	if LooksText([]byte{0x00, 0x01, 0x02}) {
		t.Fatalf("binary was detected as text")
	}

}
