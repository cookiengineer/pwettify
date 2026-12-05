package unpack

import "encoding/hex"
import "testing"

func TestDecodeVBE(t *testing.T) {

	encoded, err := hex.DecodeString("23407E5E4467414141413D3D5C6B6F244B362C4A437F565E474A7141514141413D3D5E237E40")

	if err != nil {
		t.Fatalf("could not decode test vector: %v", err)
	}

	output, ok := DecodeVBE(encoded)

	if ok == false {
		t.Fatalf("VBE marker was not detected")
	}

	if string(output) != `MsgBox "Hello"` {
		t.Fatalf("unexpected VBE output: %q", output)
	}

}

func TestDecodeVBEMultiple(t *testing.T) {

	encoded, _ := hex.DecodeString("23407E5E4467414141413D3D5C6B6F244B362C4A437F565E474A7141514141413D3D5E237E40")
	input := append(append(append([]byte{}, encoded...), '|'), encoded...)

	output, ok := DecodeVBE(input)

	if ok == false {
		t.Fatalf("VBE markers were not detected")
	}

	if string(output) != `MsgBox "Hello"|MsgBox "Hello"` {
		t.Fatalf("unexpected VBE output: %q", output)
	}

}

func TestDecodeVBENoMarker(t *testing.T) {

	input := []byte("plain script")

	output, ok := DecodeVBE(input)

	if ok {
		t.Fatalf("plain script was detected as VBE")
	}

	if string(output) != string(input) {
		t.Fatalf("input was changed: %q", output)
	}

}
