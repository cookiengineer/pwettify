package toml

import "testing"

func TestFormat(t *testing.T) {

	input := []byte("# top\n[server]\nhost=\"localhost\"\nports=[80,443]\n")
	expected := "# top\n[server]\nhost = \"localhost\"\nports = [80,443]\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatMultilineArray(t *testing.T) {

	input := []byte("ports = [\n80,\n443,\n]\n")
	expected := "ports = [\n\t80,\n\t443,\n]\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatMultilineString(t *testing.T) {

	input := []byte("text = \"\"\"\nhello\nworld\n\"\"\"\n")
	expected := "text = \"\"\"\nhello\nworld\n\"\"\"\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatComments(t *testing.T) {

	input := []byte("key = \"value\" # inline\n# standalone\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != "key = \"value\" # inline\n# standalone\n" {
		t.Fatalf("unexpected output:\n%s", output)
	}

}
