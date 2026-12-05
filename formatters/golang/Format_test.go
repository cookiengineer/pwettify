package golang

import "testing"

func TestFormat(t *testing.T) {

	input := []byte("package main\nimport \"fmt\"\nfunc main(){fmt.Println(\"hi\")}\n")
	expected := "package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(\"hi\") }\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestSupports(t *testing.T) {

	if Supports([]byte("package main\n")) == false {
		t.Fatalf("valid Go file was not supported")
	}

	if Supports([]byte("not go\n")) {
		t.Fatalf("invalid Go file was supported")
	}

}
