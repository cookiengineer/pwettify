package unpack

import "bytes"
import "compress/bzip2"
import "compress/gzip"
import "compress/zlib"
import "github.com/klauspost/compress/zstd"
import "github.com/ulikunitz/xz"

func detectGzip(buffer []byte) bool {
	return len(buffer) >= 2 && buffer[0] == 0x1f && buffer[1] == 0x8b
}

func decodeGzip(buffer []byte) ([]byte, string, error) {

	reader, err := gzip.NewReader(bytes.NewReader(buffer))

	if err != nil {
		return nil, "", err
	}

	defer reader.Close()

	name := reader.Name
	data, err := readLimited(reader)

	if err != nil {
		return nil, "", err
	}

	return data, extensionOf(name), nil

}

func detectZlib(buffer []byte) bool {

	if len(buffer) < 2 {
		return false
	}

	cmf := buffer[0]
	flg := buffer[1]

	if cmf&0x0f != 8 {
		return false
	}

	return (uint16(cmf)<<8|uint16(flg))%31 == 0

}

func decodeZlib(buffer []byte) ([]byte, string, error) {

	reader, err := zlib.NewReader(bytes.NewReader(buffer))

	if err != nil {
		return nil, "", err
	}

	defer reader.Close()

	data, err := readLimited(reader)

	if err != nil {
		return nil, "", err
	}

	return data, "", nil

}

func detectBzip2(buffer []byte) bool {
	return len(buffer) >= 3 && bytes.HasPrefix(buffer, []byte("BZh"))
}

func decodeBzip2(buffer []byte) ([]byte, string, error) {

	reader := bzip2.NewReader(bytes.NewReader(buffer))
	data, err := readLimited(reader)

	if err != nil {
		return nil, "", err
	}

	return data, "", nil

}

func detectXZ(buffer []byte) bool {
	return len(buffer) >= 6 && bytes.HasPrefix(buffer, []byte{0xfd, '7', 'z', 'X', 'Z', 0x00})
}

func decodeXZ(buffer []byte) ([]byte, string, error) {

	reader, err := xz.NewReader(bytes.NewReader(buffer))

	if err != nil {
		return nil, "", err
	}

	data, err := readLimited(reader)

	if err != nil {
		return nil, "", err
	}

	return data, "", nil

}

func detectZstd(buffer []byte) bool {
	return len(buffer) >= 4 && bytes.HasPrefix(buffer, []byte{0x28, 0xb5, 0x2f, 0xfd})
}

func decodeZstd(buffer []byte) ([]byte, string, error) {

	reader, err := zstd.NewReader(bytes.NewReader(buffer))

	if err != nil {
		return nil, "", err
	}

	defer reader.Close()

	data, err := readLimited(reader)

	if err != nil {
		return nil, "", err
	}

	return data, "", nil

}
