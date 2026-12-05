package unpack

import "bytes"
import "compress/gzip"
import "compress/zlib"
import "github.com/klauspost/compress/zstd"
import "github.com/ulikunitz/xz"
import "testing"

func TestGzip(t *testing.T) {

	payload := []byte(`{"a":1}`)
	var compressed bytes.Buffer

	writer := gzip.NewWriter(&compressed)
	writer.Write(payload)
	writer.Close()

	decoder, ok := FindDecoder(compressed.Bytes())

	if ok == false || decoder.Name != "gzip" {
		t.Fatalf("gzip was not detected")
	}

	output, _, err := decoder.Decode(compressed.Bytes())

	if err != nil {
		t.Fatalf("gzip decode returned error: %v", err)
	}

	if string(output) != string(payload) {
		t.Fatalf("unexpected gzip output: %q", output)
	}

}

func TestXZ(t *testing.T) {

	payload := []byte(`{"a":1}`)
	var compressed bytes.Buffer

	writer, err := xz.NewWriter(&compressed)

	if err != nil {
		t.Fatalf("could not create xz writer: %v", err)
	}

	writer.Write(payload)
	writer.Close()

	decoder, ok := FindDecoder(compressed.Bytes())

	if ok == false || decoder.Name != "xz" {
		t.Fatalf("xz was not detected")
	}

	output, _, err := decoder.Decode(compressed.Bytes())

	if err != nil {
		t.Fatalf("xz decode returned error: %v", err)
	}

	if string(output) != string(payload) {
		t.Fatalf("unexpected xz output: %q", output)
	}

}

func TestZstd(t *testing.T) {

	payload := []byte(`{"a":1}`)
	var compressed bytes.Buffer

	writer, err := zstd.NewWriter(&compressed)

	if err != nil {
		t.Fatalf("could not create zstd writer: %v", err)
	}

	writer.Write(payload)
	writer.Close()

	decoder, ok := FindDecoder(compressed.Bytes())

	if ok == false || decoder.Name != "zstd" {
		t.Fatalf("zstd was not detected")
	}

	output, _, err := decoder.Decode(compressed.Bytes())

	if err != nil {
		t.Fatalf("zstd decode returned error: %v", err)
	}

	if string(output) != string(payload) {
		t.Fatalf("unexpected zstd output: %q", output)
	}

}

func TestZlib(t *testing.T) {

	payload := []byte(`{"a":1}`)
	var compressed bytes.Buffer

	writer := zlib.NewWriter(&compressed)
	writer.Write(payload)
	writer.Close()

	decoder, ok := FindDecoder(compressed.Bytes())

	if ok == false || decoder.Name != "zlib" {
		t.Fatalf("zlib was not detected")
	}

	output, _, err := decoder.Decode(compressed.Bytes())

	if err != nil {
		t.Fatalf("zlib decode returned error: %v", err)
	}

	if string(output) != string(payload) {
		t.Fatalf("unexpected zlib output: %q", output)
	}

}
