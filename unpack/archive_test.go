package unpack

import "archive/tar"
import "archive/zip"
import "bytes"
import "testing"

func TestZipArchive(t *testing.T) {

	var compressed bytes.Buffer
	writer := zip.NewWriter(&compressed)

	file, err := writer.Create("payload.json")

	if err != nil {
		t.Fatalf("could not create zip entry: %v", err)
	}

	file.Write([]byte(`{"a":1}`))
	writer.Close()

	archive, ok := FindArchive(compressed.Bytes())

	if ok == false || archive.Name != "zip" {
		t.Fatalf("zip archive was not detected")
	}

	entries := make([]Entry, 0)

	err = archive.Walk(compressed.Bytes(), func(entry Entry) error {
		entries = append(entries, entry)
		return nil
	})

	if err != nil {
		t.Fatalf("zip walk returned error: %v", err)
	}

	if len(entries) != 1 || entries[0].Name != "payload.json" || string(entries[0].Data) != `{"a":1}` {
		t.Fatalf("unexpected zip entries: %#v", entries)
	}

}

func TestTarArchive(t *testing.T) {

	var compressed bytes.Buffer
	writer := tar.NewWriter(&compressed)

	payload := []byte(`{"a":1}`)
	header := &tar.Header{
		Name:     "payload.json",
		Mode:     0644,
		Size:     int64(len(payload)),
		Typeflag: tar.TypeReg,
	}

	if err := writer.WriteHeader(header); err != nil {
		t.Fatalf("could not write tar header: %v", err)
	}

	writer.Write(payload)
	writer.Close()

	archive, ok := FindArchive(compressed.Bytes())

	if ok == false || archive.Name != "tar" {
		t.Fatalf("tar archive was not detected")
	}

	entries := make([]Entry, 0)

	err := archive.Walk(compressed.Bytes(), func(entry Entry) error {
		entries = append(entries, entry)
		return nil
	})

	if err != nil {
		t.Fatalf("tar walk returned error: %v", err)
	}

	if len(entries) != 1 || entries[0].Name != "payload.json" || string(entries[0].Data) != string(payload) {
		t.Fatalf("unexpected tar entries: %#v", entries)
	}

}

func TestCleanName(t *testing.T) {

	if name := cleanName("../a/./b.txt"); name != "a/b.txt" {
		t.Fatalf("unexpected clean name: %q", name)
	}

}
