package unpack

import "encoding/base64"
import "encoding/binary"
import "strings"
import "testing"
import "unicode/utf16"

func TestDecodePowerShellEncodedCommand(t *testing.T) {

	command := `Write-Host "hi"`
	units := utf16.Encode([]rune(command))
	raw := make([]byte, len(units)*2)

	for index, unit := range units {
		binary.LittleEndian.PutUint16(raw[index*2:], unit)
	}

	encoded := base64.StdEncoding.EncodeToString(raw)
	input := []byte("powershell.exe -EncodedCommand " + encoded)

	output, ok := DecodePowerShellEncodedCommands(input)

	if ok == false {
		t.Fatalf("encoded command was not detected")
	}

	if strings.Contains(string(output), command) == false {
		t.Fatalf("decoded command was missing:\n%s", output)
	}

}

func TestDecodePowerShellNoCommand(t *testing.T) {

	input := []byte("Write-Host \"hello\"")

	output, ok := DecodePowerShellEncodedCommands(input)

	if ok {
		t.Fatalf("plain script was detected as an encoded command")
	}

	if string(output) != string(input) {
		t.Fatalf("input was changed")
	}

}

func TestDecodePowerShellIgnoresEncoding(t *testing.T) {

	input := []byte("-Encoding utf8")

	if _, ok := DecodePowerShellEncodedCommands(input); ok {
		t.Fatalf("encoding parameter was detected as an encoded command")
	}

}
