package powershell

import "testing"

func TestFormatFunction(t *testing.T) {

	input := []byte("function Test {\nWrite-Host \"hello\"\nif ($x -eq 1) {\nWrite-Host \"one\"\n}\n}\n")
	expected := "function Test {\n\tWrite-Host \"hello\"\n\tif ($x -eq 1) {\n\t\tWrite-Host \"one\"\n\t}\n}\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatPathAndPipeline(t *testing.T) {

	input := []byte("Get-ChildItem -Path . | Where-Object { $_.Name -like \"*.txt\" }\n")
	expected := "Get-ChildItem -Path . | Where-Object {\n\t$_.Name -like \"*.txt\"\n}\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatHereString(t *testing.T) {

	input := []byte("$text = @\"\nhello\n\"@\nWrite-Host $text\n")
	expected := "$text = @\"\nhello\n\"@\nWrite-Host $text\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatComments(t *testing.T) {

	input := []byte("# top\n$x = 1 # inline\n<# block #>\nWrite-Host $x\n")
	expected := "# top\n$x = 1 # inline\n<# block #>\nWrite-Host $x\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatSpecialOperators(t *testing.T) {

	input := []byte("$a = [System.IO.Path]::GetTempPath()\n$b = 1..10\n$c = @()\n")

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if result != "$a = [System.IO.Path]::GetTempPath()\n$b = 1..10\n$c = @()\n" {
		t.Fatalf("unexpected output:\n%s", result)
	}

}
