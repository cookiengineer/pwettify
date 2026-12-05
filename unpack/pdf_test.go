package unpack

import "bytes"
import "compress/zlib"
import "strconv"
import "strings"
import "testing"

func TestExtractPDFJavaScript(t *testing.T) {

	pdf := "%PDF-1.4\n" +
		"1 0 obj\n" +
		"<< /S /JavaScript /JS (app.alert\\(\"hello\"\\);) >>\n" +
		"endobj\n" +
		"%%EOF\n"

	output, ok := ExtractPDFJavaScript([]byte(pdf))

	if ok == false {
		t.Fatalf("PDF JavaScript was not detected")
	}

	if strings.Contains(string(output), `app.alert("hello");`) == false {
		t.Fatalf("unexpected PDF JavaScript output:\n%s", output)
	}

}

func TestExtractPDFJavaScriptArray(t *testing.T) {

	pdf := "%PDF-1.4\n" +
		"1 0 obj\n" +
		"<< /S /JavaScript /JS [ (app.alert\\(\"a\"\\);) (app.alert\\(\"b\"\\);) ] >>\n" +
		"endobj\n" +
		"%%EOF\n"

	output, ok := ExtractPDFJavaScript([]byte(pdf))

	if ok == false {
		t.Fatalf("PDF JavaScript array was not detected")
	}

	result := string(output)

	if strings.Contains(result, `app.alert("a");`) == false || strings.Contains(result, `app.alert("b");`) == false {
		t.Fatalf("unexpected PDF JavaScript array output:\n%s", result)
	}

}

func TestExtractPDFJavaScriptStream(t *testing.T) {

	var compressed bytes.Buffer
	writer := zlib.NewWriter(&compressed)
	writer.Write([]byte(`<< /S /JavaScript /JS (var x=1;) >>`))
	writer.Close()

	pdf := "%PDF-1.4\n" +
		"1 0 obj\n" +
		"<< /Filter /FlateDecode /Length " + strconv.Itoa(compressed.Len()) + " >>\n" +
		"stream\n" +
		compressed.String() + "\n" +
		"endstream\n" +
		"endobj\n" +
		"%%EOF\n"

	output, ok := ExtractPDFJavaScript([]byte(pdf))

	if ok == false {
		t.Fatalf("compressed PDF JavaScript was not detected")
	}

	if strings.Contains(string(output), "var x=1;") == false {
		t.Fatalf("unexpected PDF JavaScript output:\n%s", output)
	}

}

func TestExtractPDFJavaScriptNone(t *testing.T) {

	if _, ok := ExtractPDFJavaScript([]byte("%PDF-1.4\n%%EOF\n")); ok {
		t.Fatalf("empty PDF was detected as containing JavaScript")
	}

}
