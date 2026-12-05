package unpack

import "bytes"
import "encoding/binary"
import "errors"
import "github.com/richardlehane/mscfb"
import "golang.org/x/text/encoding/charmap"
import "golang.org/x/text/encoding/htmlindex"
import "golang.org/x/text/encoding/unicode"
import "io"
import "strconv"
import "strings"

type VBAModule struct {
	Name   string
	Stream string
	Source string
}

type vbaModuleInfo struct {
	Name   string
	Stream string
	Offset uint32
}

func IsCFB(buffer []byte) bool {

	return len(buffer) >= 8 &&
		buffer[0] == 0xd0 && buffer[1] == 0xcf && buffer[2] == 0x11 && buffer[3] == 0xe0 &&
		buffer[4] == 0xa1 && buffer[5] == 0xb1 && buffer[6] == 0x1a && buffer[7] == 0xe1

}

func ExtractVBAProject(buffer []byte) ([]VBAModule, error) {

	if IsCFB(buffer) == false {
		return nil, errors.New("not a CFB container")
	}

	reader, err := mscfb.New(bytes.NewReader(buffer))

	if err != nil {
		return nil, err
	}

	streams := make(map[string][]byte)

	for {

		entry, err := reader.Next()

		if err == io.EOF {
			break
		} else if err != nil {
			return nil, err
		}

		if entry.FileInfo().IsDir() {
			continue
		}

		if entry.Size <= 0 || entry.Size > MaxDecodedSize {
			continue
		}

		data, err := readLimited(entry)

		if err != nil {
			continue
		}

		path := strings.ToLower(strings.Join(entry.Path, "/"))

		if path != "" {
			path += "/"
		}

		path += strings.ToLower(entry.Name)
		streams[path] = data

		if _, exists := streams[strings.ToLower(entry.Name)]; exists == false {
			streams[strings.ToLower(entry.Name)] = data
		}

	}

	dir, exists := streams["vba/dir"]

	if exists == false {
		for path, data := range streams {
			if strings.HasSuffix(path, "/dir") && strings.Contains(path, "vba") {
				dir = data
				exists = true
				break
			}
		}
	}

	if exists == false {
		return nil, errors.New("VBA dir stream not found")
	}

	decompressed, err := ovbaDecompress(dir)

	if err != nil {
		return nil, err
	}

	codePage, modules, err := parseVBADir(decompressed)

	if err != nil {
		return nil, err
	}

	result := make([]VBAModule, 0, len(modules))

	for _, module := range modules {

		if module.Stream == "" {
			continue
		}

		stream, exists := streams["vba/"+strings.ToLower(module.Stream)]

		if exists == false {
			for path, data := range streams {
				if strings.HasSuffix(path, "/"+strings.ToLower(module.Stream)) {
					stream = data
					exists = true
					break
				}
			}
		}

		if exists == false {
			continue
		}

		if int(module.Offset) > len(stream) {
			continue
		}

		source, err := ovbaDecompress(stream[module.Offset:])

		if err != nil {
			continue
		}

		result = append(result, VBAModule{
			Name:   module.Name,
			Stream: module.Stream,
			Source: strings.TrimRight(decodeVBAString(source, codePage), "\x00"),
		})

	}

	return result, nil

}

func parseVBADir(data []byte) (uint16, []vbaModuleInfo, error) {

	codePage := uint16(1252)
	modules := make([]vbaModuleInfo, 0)

	var current *vbaModuleInfo
	position := 0

	for position+2 <= len(data) {

		recordID := binary.LittleEndian.Uint16(data[position:])
		position += 2

		if recordID == 0x0010 {
			break
		}

		if recordID == 0x0009 {
			if position+10 <= len(data) {
				position += 10
			}
			continue
		}

		if position+4 > len(data) {
			break
		}

		size := int(binary.LittleEndian.Uint32(data[position:]))
		position += 4

		if size < 0 || position+size > len(data) {
			break
		}

		payload := data[position : position+size]
		position += size

		switch recordID {

		case 0x0003:
			if len(payload) >= 2 {
				codePage = binary.LittleEndian.Uint16(payload)
			}

		case 0x0019:
			if current != nil {
				modules = append(modules, *current)
			}
			current = &vbaModuleInfo{Name: decodeVBAString(payload, codePage)}

		case 0x0047:
			if current != nil {
				if name := decodeVBAUnicode(payload); name != "" {
					current.Name = name
				}
			}

		case 0x001A:
			if current != nil {
				current.Stream = decodeVBAString(payload, codePage)
			}

		case 0x0032:
			if current != nil {
				if stream := decodeVBAUnicode(payload); stream != "" {
					current.Stream = stream
				}
			}

		case 0x0031:
			if current != nil && len(payload) >= 4 {
				current.Offset = binary.LittleEndian.Uint32(payload)
			}

		case 0x002B:
			if current != nil {
				modules = append(modules, *current)
				current = nil
			}

		}

	}

	if current != nil {
		modules = append(modules, *current)
	}

	return codePage, modules, nil

}

func decodeVBAUnicode(data []byte) string {

	decoder := unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM).NewDecoder()
	decoded, err := decoder.Bytes(data)

	if err != nil {
		return ""
	}

	return strings.TrimRight(string(decoded), "\x00")

}

func decodeVBAString(data []byte, codePage uint16) string {

	if codePage == 0 || codePage == 65001 {
		return string(data)
	}

	if codePage == 1200 {
		return decodeVBAUnicode(data)
	}

	label := vbaCodePageLabel(codePage)

	if label != "" {

		if encoding, err := htmlindex.Get(label); err == nil {
			if decoded, err := encoding.NewDecoder().Bytes(data); err == nil {
				return strings.TrimRight(string(decoded), "\x00")
			}
		}

	}

	decoded, err := charmap.ISO8859_1.NewDecoder().Bytes(data)

	if err == nil {
		return strings.TrimRight(string(decoded), "\x00")
	}

	return strings.TrimRight(string(data), "\x00")

}

func vbaCodePageLabel(codePage uint16) string {

	switch codePage {
	case 866:
		return "ibm866"
	case 874:
		return "windows-874"
	case 932:
		return "shift_jis"
	case 936:
		return "gbk"
	case 949:
		return "euc-kr"
	case 950:
		return "big5"
	case 20127:
		return "us-ascii"
	case 1250, 1251, 1252, 1253, 1254, 1255, 1256, 1257, 1258:
		return "windows-" + strconv.Itoa(int(codePage))
	}

	return ""

}
