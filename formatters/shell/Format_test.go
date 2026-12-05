package shell

import "strings"
import "testing"

func TestFormat(t *testing.T) {

	input := []byte("#!/bin/bash\nif [ -f x ];then echo yes;fi\n")
	expected := "#!/bin/bash\nif [ -f x ]; then echo yes; fi\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatPreservesComments(t *testing.T) {

	input := []byte("# hello\nif true; then\n\t# inner\n\techo yes\nfi\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if strings.Contains(result, "# hello") == false || strings.Contains(result, "# inner") == false {
		t.Fatalf("comments were lost:\n%s", result)
	}

}

func TestSupports(t *testing.T) {

	if Supports([]byte("if true; then echo yes; fi\n")) == false {
		t.Fatalf("valid shell script was not supported")
	}

	if Supports([]byte("if true; then\n")) {
		t.Fatalf("invalid shell script was supported")
	}

}
