package json

import "strings"
import "testing"

func TestFormatPreservesNumbersAndOrder(t *testing.T) {

	input := []byte(`{"big":12345678901234567890,"first":1,"text":"hello \"world\""}`)
	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if strings.Contains(result, "12345678901234567890") == false {
		t.Fatalf("large number was changed:\n%s", result)
	}

	big := strings.Index(result, `"big"`)
	first := strings.Index(result, `"first"`)

	if big < 0 || first < 0 || big > first {
		t.Fatalf("key order was changed:\n%s", result)
	}

}

func TestSupports(t *testing.T) {

	if Supports([]byte(`{"a":1}`)) == false {
		t.Fatalf("JSON object was not supported")
	}

	if Supports([]byte(`[1,2]`)) == false {
		t.Fatalf("JSON array was not supported")
	}

	if Supports([]byte(`1`)) {
		t.Fatalf("JSON scalar was supported by detection")
	}

	if Supports([]byte(`not json`)) {
		t.Fatalf("invalid JSON was supported")
	}

}
