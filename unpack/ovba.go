package unpack

import "errors"

func ovbaDecompress(data []byte) ([]byte, error) {

	if len(data) == 0 || data[0] != 0x01 {
		return nil, errors.New("invalid MS-OVBA stream signature")
	}

	pos := 1
	out := make([]byte, 0, len(data)*4)

	for pos < len(data) {

		if len(out) > MaxDecodedSize {
			return nil, ErrTooLarge
		}

		if pos+2 > len(data) {
			return nil, errors.New("truncated MS-OVBA chunk header")
		}

		header := uint16(data[pos]) | uint16(data[pos+1])<<8
		chunkDataSize := int(header&0x0fff) + 1
		signature := (header >> 12) & 0x7
		flag := (header >> 15) & 0x1

		if signature != 0x3 {
			return nil, errors.New("invalid MS-OVBA chunk signature")
		}

		pos += 2

		if pos+chunkDataSize > len(data) {
			return nil, errors.New("truncated MS-OVBA chunk")
		}

		chunkStart := len(out)
		chunkEnd := pos + chunkDataSize

		if flag == 0 {

			if chunkDataSize != 4096 {
				return nil, errors.New("invalid raw MS-OVBA chunk size")
			}

			out = append(out, data[pos:pos+4096]...)
			pos += 4096
			continue

		}

		for pos < chunkEnd {

			flagByte := data[pos]
			pos++

			for bit := 0; bit < 8 && pos < chunkEnd; bit++ {

				if (flagByte>>bit)&1 == 0 {
					out = append(out, data[pos])
					pos++
					continue
				}

				if pos+2 > len(data) {
					return nil, errors.New("truncated MS-OVBA copy token")
				}

				token := uint16(data[pos]) | uint16(data[pos+1])<<8
				pos += 2

				lengthMask, offsetMask, bitCount := ovbaCopyTokenHelp(len(out), chunkStart)
				length := int(token&lengthMask) + 3
				offset := int((token&offsetMask)>>(16-bitCount)) + 1

				copySource := len(out) - offset

				if copySource < chunkStart {
					return nil, errors.New("invalid MS-OVBA copy token offset")
				}

				for index := 0; index < length; index++ {
					out = append(out, out[copySource])
					copySource++
				}

				if len(out) > MaxDecodedSize {
					return nil, ErrTooLarge
				}

			}

		}

	}

	return out, nil

}

func ovbaCopyTokenHelp(current int, chunkStart int) (uint16, uint16, int) {

	difference := current - chunkStart

	if difference < 1 {
		difference = 1
	}

	bitCount := ceilLog2(difference)

	if bitCount < 4 {
		bitCount = 4
	}

	lengthMask := uint16(0xffff >> bitCount)
	offsetMask := ^lengthMask

	return lengthMask, offsetMask, bitCount

}

func ceilLog2(value int) int {

	bitCount := 0

	for (1 << bitCount) < value {
		bitCount++
	}

	return bitCount

}
