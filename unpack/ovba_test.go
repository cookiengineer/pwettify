package unpack

import "encoding/binary"
import "testing"

func TestOVBALiteralChunk(t *testing.T) {

	payload := []byte{0x00, 'H', 'e', 'l', 'l', 'o'}
	header := uint16(0xB000) | uint16(len(payload)-1)

	input := make([]byte, 0, 1+2+len(payload))
	input = append(input, 0x01)
	input = binary.LittleEndian.AppendUint16(input, header)
	input = append(input, payload...)

	output, err := ovbaDecompress(input)

	if err != nil {
		t.Fatalf("ovbaDecompress returned error: %v", err)
	}

	if string(output) != "Hello" {
		t.Fatalf("unexpected output: %q", output)
	}

}

func TestOVBACopyToken(t *testing.T) {

	payload := []byte{0x02, 'A', 0x00, 0x00}
	header := uint16(0xB000) | uint16(len(payload)-1)

	input := make([]byte, 0, 1+2+len(payload))
	input = append(input, 0x01)
	input = binary.LittleEndian.AppendUint16(input, header)
	input = append(input, payload...)

	output, err := ovbaDecompress(input)

	if err != nil {
		t.Fatalf("ovbaDecompress returned error: %v", err)
	}

	if string(output) != "AAAA" {
		t.Fatalf("unexpected output: %q", output)
	}

}

func TestOVBARawChunk(t *testing.T) {

	payload := make([]byte, 4096)

	for index := range payload {
		payload[index] = byte(index % 256)
	}

	input := make([]byte, 0, 1+2+len(payload))
	input = append(input, 0x01)
	input = binary.LittleEndian.AppendUint16(input, 0x3FFF)
	input = append(input, payload...)

	output, err := ovbaDecompress(input)

	if err != nil {
		t.Fatalf("ovbaDecompress returned error: %v", err)
	}

	if len(output) != 4096 {
		t.Fatalf("unexpected output length: %d", len(output))
	}

	for index := range payload {
		if output[index] != payload[index] {
			t.Fatalf("output differs at index %d", index)
		}
	}

}

func TestOVBAInvalidSignature(t *testing.T) {

	if _, err := ovbaDecompress([]byte{0x02}); err == nil {
		t.Fatalf("expected an error for an invalid signature")
	}

}
