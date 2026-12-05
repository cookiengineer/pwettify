package unpack

import "bytes"
import "errors"
import "io"
import "path"
import "strings"

const (
	MaxDecodedSize = 512 << 20
	MaxDepth       = 8
	MaxEntries     = 8 * 1024
)

var ErrTooLarge = errors.New("decoded payload exceeds size limit")
var ErrTooManyEntries = errors.New("archive contains too many entries")

type Decoder struct {
	Name   string
	Detect func(buffer []byte) bool
	Decode func(buffer []byte) ([]byte, string, error)
}

type Archive struct {
	Name   string
	Detect func(buffer []byte) bool
	Walk   func(buffer []byte, callback func(Entry) error) error
}

type Entry struct {
	Name string
	Data []byte
}

var Decoders = []Decoder{
	{"gzip", detectGzip, decodeGzip},
	{"zlib", detectZlib, decodeZlib},
	{"bzip2", detectBzip2, decodeBzip2},
	{"xz", detectXZ, decodeXZ},
	{"zstd", detectZstd, decodeZstd},
	{"utf16", detectUTF16, decodeUTF16},
	{"base64", detectBase64, decodeBase64},
	{"hex", detectHex, decodeHex},
}

var Archives = []Archive{
	{"zip", detectZip, walkZip},
	{"tar", detectTar, walkTar},
	{"7z", detectSevenZip, walkSevenZip},
	{"rar", detectRAR, walkRAR},
}

var passwords = []string{"", "infected", "malware", "password", "virus"}

func FindDecoder(buffer []byte) (Decoder, bool) {

	for _, decoder := range Decoders {
		if decoder.Detect(buffer) {
			return decoder, true
		}
	}

	return Decoder{}, false

}

func FindArchive(buffer []byte) (Archive, bool) {

	for _, archive := range Archives {
		if archive.Detect(buffer) {
			return archive, true
		}
	}

	return Archive{}, false

}

func LooksText(buffer []byte) bool {

	if len(buffer) == 0 {
		return true
	}

	if bytes.IndexByte(buffer, 0) >= 0 {
		return false
	}

	printable := 0

	for _, current := range buffer {

		if current == '\n' || current == '\r' || current == '\t' || (current >= 0x20 && current != 0x7f) {
			printable++
		}

	}

	return printable*100/len(buffer) >= 90

}

func readLimited(reader io.Reader) ([]byte, error) {

	limited := io.LimitReader(reader, MaxDecodedSize+1)
	data, err := io.ReadAll(limited)

	if err != nil {
		return nil, err
	}

	if len(data) > MaxDecodedSize {
		return nil, ErrTooLarge
	}

	return data, nil

}

func extensionOf(name string) string {

	name = strings.ReplaceAll(name, "\\", "/")

	return strings.ToLower(strings.TrimPrefix(path.Ext(path.Base(name)), "."))

}

func cleanName(name string) string {

	name = strings.ReplaceAll(name, "\\", "/")

	parts := strings.Split(name, "/")
	clean := make([]string, 0, len(parts))

	for _, part := range parts {

		if part == "" || part == "." || part == ".." {
			continue
		}

		clean = append(clean, part)

	}

	if len(clean) == 0 {
		return "entry"
	}

	return strings.Join(clean, "/")

}

func isKnownMagic(buffer []byte) bool {

	return detectGzip(buffer) ||
		detectZlib(buffer) ||
		detectBzip2(buffer) ||
		detectXZ(buffer) ||
		detectZstd(buffer) ||
		detectZip(buffer) ||
		detectTar(buffer) ||
		detectSevenZip(buffer) ||
		detectRAR(buffer) ||
		bytes.HasPrefix(buffer, []byte("%PDF-"))

}
