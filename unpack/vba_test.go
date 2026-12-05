package unpack

import "encoding/binary"
import "testing"

func TestParseVBADir(t *testing.T) {

	data := make([]byte, 0)

	data = appendRecord(data, 0x0003, []byte{0xE4, 0x04})
	data = appendRecord(data, 0x000F, []byte{0x01, 0x00})
	data = appendRecord(data, 0x0019, []byte("Module1"))
	data = appendRecord(data, 0x001A, []byte("Module1"))
	data = appendRecord(data, 0x0031, []byte{0x00, 0x00, 0x00, 0x00})
	data = appendRecord(data, 0x0021, nil)
	data = appendRecord(data, 0x002B, nil)

	data = binary.LittleEndian.AppendUint16(data, 0x0010)
	data = binary.LittleEndian.AppendUint32(data, 0x00000000)

	codePage, modules, err := parseVBADir(data)

	if err != nil {
		t.Fatalf("parseVBADir returned error: %v", err)
	}

	if codePage != 1252 {
		t.Fatalf("unexpected code page: %d", codePage)
	}

	if len(modules) != 1 {
		t.Fatalf("unexpected module count: %d", len(modules))
	}

	if modules[0].Name != "Module1" || modules[0].Stream != "Module1" || modules[0].Offset != 0 {
		t.Fatalf("unexpected module: %#v", modules[0])
	}

}

func TestIsCFB(t *testing.T) {

	if IsCFB([]byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1}) == false {
		t.Fatalf("CFB magic was not detected")
	}

	if IsCFB([]byte("not cfb")) {
		t.Fatalf("plain text was detected as CFB")
	}

}

func TestExtractVBAProjectNotCFB(t *testing.T) {

	if _, err := ExtractVBAProject([]byte("not cfb")); err == nil {
		t.Fatalf("expected an error for a non-CFB input")
	}

}

func appendRecord(data []byte, id uint16, payload []byte) []byte {

	data = binary.LittleEndian.AppendUint16(data, id)
	data = binary.LittleEndian.AppendUint32(data, uint32(len(payload)))
	data = append(data, payload...)

	return data

}
