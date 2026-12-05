package yaml

import "strings"
import "testing"

func TestFormatPreservesComments(t *testing.T) {

	input := []byte("# comment\nkey: value\nlist:\n  - a\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if strings.Contains(string(output), "# comment") == false {
		t.Fatalf("comment was lost:\n%s", output)
	}

}

func TestSupports(t *testing.T) {

	if Supports([]byte("key: value\n")) == false {
		t.Fatalf("YAML mapping was not supported")
	}

	if Supports([]byte("- a\n- b\n")) == false {
		t.Fatalf("YAML sequence was not supported")
	}

	if Supports([]byte("plain text\n")) {
		t.Fatalf("YAML scalar was supported by detection")
	}

}
