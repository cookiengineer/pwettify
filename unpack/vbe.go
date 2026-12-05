package unpack

// Microsoft Script Encoder (VBE/JSE) decoder.
// The decode and combination tables are public data, as documented by
// Didier Stevens' public-domain decode-vbe.py.

import "strings"

const vbeStart = "#@~^"
const vbeEnd = "==^#~@"

var vbeDecode = [128][3]byte{
	{0, 0, 0},       // 0
	{1, 1, 1},       // 1
	{2, 2, 2},       // 2
	{3, 3, 3},       // 3
	{4, 4, 4},       // 4
	{5, 5, 5},       // 5
	{6, 6, 6},       // 6
	{7, 7, 7},       // 7
	{8, 8, 8},       // 8
	{87, 110, 123},  // 9
	{74, 76, 65},    // 10
	{11, 11, 11},    // 11
	{12, 12, 12},    // 12
	{74, 76, 65},    // 13
	{14, 14, 14},    // 14
	{15, 15, 15},    // 15
	{16, 16, 16},    // 16
	{17, 17, 17},    // 17
	{18, 18, 18},    // 18
	{19, 19, 19},    // 19
	{20, 20, 20},    // 20
	{21, 21, 21},    // 21
	{22, 22, 22},    // 22
	{23, 23, 23},    // 23
	{24, 24, 24},    // 24
	{25, 25, 25},    // 25
	{26, 26, 26},    // 26
	{27, 27, 27},    // 27
	{28, 28, 28},    // 28
	{29, 29, 29},    // 29
	{30, 30, 30},    // 30
	{31, 31, 31},    // 31
	{46, 45, 50},    // 32
	{71, 117, 48},   // 33
	{122, 82, 33},   // 34
	{86, 96, 41},    // 35
	{66, 113, 91},   // 36
	{106, 94, 56},   // 37
	{47, 73, 51},    // 38
	{38, 92, 61},    // 39
	{73, 98, 88},    // 40
	{65, 125, 58},   // 41
	{52, 41, 53},    // 42
	{50, 54, 101},   // 43
	{91, 32, 57},    // 44
	{118, 124, 92},  // 45
	{114, 122, 86},  // 46
	{67, 127, 115},  // 47
	{56, 107, 102},  // 48
	{57, 99, 78},    // 49
	{112, 51, 69},   // 50
	{69, 43, 107},   // 51
	{104, 104, 98},  // 52
	{113, 81, 89},   // 53
	{79, 102, 120},  // 54
	{9, 118, 94},    // 55
	{98, 49, 125},   // 56
	{68, 100, 74},   // 57
	{35, 84, 109},   // 58
	{117, 67, 113},  // 59
	{74, 76, 65},    // 60
	{126, 58, 96},   // 61
	{74, 76, 65},    // 62
	{94, 126, 83},   // 63
	{64, 76, 64},    // 64
	{119, 69, 66},   // 65
	{74, 44, 39},    // 66
	{97, 42, 72},    // 67
	{93, 116, 114},  // 68
	{34, 39, 117},   // 69
	{75, 55, 49},    // 70
	{111, 68, 55},   // 71
	{78, 121, 77},   // 72
	{59, 89, 82},    // 73
	{76, 47, 34},    // 74
	{80, 111, 84},   // 75
	{103, 38, 106},  // 76
	{42, 114, 71},   // 77
	{125, 106, 100}, // 78
	{116, 57, 45},   // 79
	{84, 123, 32},   // 80
	{43, 63, 127},   // 81
	{45, 56, 46},    // 82
	{44, 119, 76},   // 83
	{48, 103, 93},   // 84
	{110, 83, 126},  // 85
	{107, 71, 108},  // 86
	{102, 52, 111},  // 87
	{53, 120, 121},  // 88
	{37, 93, 116},   // 89
	{33, 48, 67},    // 90
	{100, 35, 38},   // 91
	{77, 90, 118},   // 92
	{82, 91, 37},    // 93
	{99, 108, 36},   // 94
	{63, 72, 43},    // 95
	{123, 85, 40},   // 96
	{120, 112, 35},  // 97
	{41, 105, 65},   // 98
	{40, 46, 52},    // 99
	{115, 76, 9},    // 100
	{89, 33, 42},    // 101
	{51, 36, 68},    // 102
	{127, 78, 63},   // 103
	{109, 80, 119},  // 104
	{85, 9, 59},     // 105
	{83, 86, 85},    // 106
	{124, 115, 105}, // 107
	{58, 53, 97},    // 108
	{95, 97, 99},    // 109
	{101, 75, 80},   // 110
	{70, 88, 103},   // 111
	{88, 59, 81},    // 112
	{49, 87, 73},    // 113
	{105, 34, 79},   // 114
	{108, 109, 70},  // 115
	{90, 77, 104},   // 116
	{72, 37, 124},   // 117
	{39, 40, 54},    // 118
	{92, 70, 112},   // 119
	{61, 74, 110},   // 120
	{36, 50, 122},   // 121
	{121, 65, 47},   // 122
	{55, 61, 95},    // 123
	{96, 95, 75},    // 124
	{81, 79, 90},    // 125
	{32, 66, 44},    // 126
	{54, 101, 87},   // 127
}

var vbeCombination = [64]byte{
	0, 1, 2, 0, 1, 2, 1, 2, 2, 1, 2, 1, 0, 2, 1, 2,
	0, 2, 1, 2, 0, 0, 1, 2, 2, 1, 0, 2, 1, 2, 2, 1,
	0, 0, 2, 1, 2, 1, 2, 0, 2, 0, 0, 1, 2, 0, 2, 1,
	0, 2, 1, 2, 0, 0, 1, 2, 2, 0, 0, 1, 2, 0, 2, 1,
}

func DecodeVBE(buffer []byte) ([]byte, bool) {

	content := string(buffer)

	var result strings.Builder
	found := false

	for {

		start := strings.Index(content, vbeStart)

		if start < 0 {
			break
		}

		search := start + len(vbeStart) + 6

		if search > len(content) {
			break
		}

		equals := strings.Index(content[search:], "==")

		if equals < 0 {
			break
		}

		dataStart := search + equals + 2
		end := strings.Index(content[dataStart:], vbeEnd)

		if end < 0 {
			break
		}

		dataEnd := dataStart + end - 6

		if dataEnd < dataStart {
			break
		}

		result.WriteString(content[:start])
		result.WriteString(decodeVBEBlock(content[dataStart:dataEnd]))

		content = content[dataStart+end+len(vbeEnd):]
		found = true

	}

	if found == false {
		return buffer, false
	}

	result.WriteString(content)

	return []byte(result.String()), true

}

func decodeVBEBlock(data string) string {

	data = strings.NewReplacer(
		"@&", "\n",
		"@#", "\r",
		"@*", ">",
		"@!", "<",
		"@$", "@",
	).Replace(data)

	var result strings.Builder
	index := -1

	for position := 0; position < len(data); position++ {

		current := data[position]

		if current < 128 {
			index++
		}

		if (current == 9 || (current > 31 && current < 128)) && current != 60 && current != 62 && current != 64 {

			combination := vbeCombination[((index%64)+64)%64]
			result.WriteByte(vbeDecode[current][combination])

		} else {
			result.WriteByte(current)
		}

	}

	return result.String()

}
