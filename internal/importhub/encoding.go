package importhub

import (
	"bytes"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// DecodeBytes auto-detects UTF-8 (BOM), UTF-16LE/BE, Windows-1252 / Latin-1
// and returns UTF-8 text plus the detected encoding label.
func DecodeBytes(raw []byte) (text string, encoding string, err error) {
	if len(raw) == 0 {
		return "", "utf-8", nil
	}
	if bytes.HasPrefix(raw, []byte{0xEF, 0xBB, 0xBF}) {
		return string(raw[3:]), "utf-8-bom", nil
	}
	if bytes.HasPrefix(raw, []byte{0xFF, 0xFE}) {
		return decodeUTF16(raw[2:], false), "utf-16le", nil
	}
	if bytes.HasPrefix(raw, []byte{0xFE, 0xFF}) {
		return decodeUTF16(raw[2:], true), "utf-16be", nil
	}
	if looksLikeUTF16LE(raw) {
		return decodeUTF16(raw, false), "utf-16le", nil
	}
	if utf8.Valid(raw) {
		return string(raw), "utf-8", nil
	}
	return decodeWindows1252(raw), "windows-1252", nil
}

func decodeUTF16(raw []byte, bigEndian bool) string {
	if len(raw)%2 != 0 {
		raw = raw[:len(raw)-1]
	}
	u16 := make([]uint16, len(raw)/2)
	for i := 0; i < len(u16); i++ {
		if bigEndian {
			u16[i] = uint16(raw[2*i])<<8 | uint16(raw[2*i+1])
		} else {
			u16[i] = uint16(raw[2*i+1])<<8 | uint16(raw[2*i])
		}
	}
	return string(utf16.Decode(u16))
}

func looksLikeUTF16LE(raw []byte) bool {
	if len(raw) < 4 || len(raw)%2 != 0 {
		return false
	}
	nulls := 0
	sample := raw
	if len(sample) > 200 {
		sample = sample[:200]
	}
	for i := 1; i < len(sample); i += 2 {
		if sample[i] == 0 {
			nulls++
		}
	}
	return nulls > len(sample)/6
}

// decodeWindows1252 maps bytes to Unicode (covers ISO-8859-1 for 0x00-0x7F/0xA0-0xFF
// plus Windows-1252 C1 replacements for 0x80-0x9F).
func decodeWindows1252(raw []byte) string {
	var b strings.Builder
	b.Grow(len(raw))
	for _, c := range raw {
		if c < 0x80 || c >= 0xA0 {
			b.WriteRune(rune(c))
			continue
		}
		if r, ok := win1252C1[c]; ok {
			b.WriteRune(r)
		} else {
			b.WriteRune(rune(c))
		}
	}
	return b.String()
}

var win1252C1 = map[byte]rune{
	0x80: 0x20AC, 0x82: 0x201A, 0x83: 0x0192, 0x84: 0x201E, 0x85: 0x2026,
	0x86: 0x2020, 0x87: 0x2021, 0x88: 0x02C6, 0x89: 0x2030, 0x8A: 0x0160,
	0x8B: 0x2039, 0x8C: 0x0152, 0x8E: 0x017D, 0x91: 0x2018, 0x92: 0x2019,
	0x93: 0x201C, 0x94: 0x201D, 0x95: 0x2022, 0x96: 0x2013, 0x97: 0x2014,
	0x98: 0x02DC, 0x99: 0x2122, 0x9A: 0x0161, 0x9B: 0x203A, 0x9C: 0x0153,
	0x9E: 0x017E, 0x9F: 0x0178,
}

// DetectDelimiter chooses among comma, semicolon, tab, and pipe from a sample header line.
func DetectDelimiter(sample string) rune {
	sample = strings.Split(sample, "\n")[0]
	counts := map[rune]int{',': 0, ';': 0, '\t': 0, '|': 0}
	inQuotes := false
	for _, r := range sample {
		if r == '"' {
			inQuotes = !inQuotes
			continue
		}
		if inQuotes {
			continue
		}
		if _, ok := counts[r]; ok {
			counts[r]++
		}
	}
	best := ','
	bestN := -1
	for _, d := range []rune{',', ';', '\t', '|'} {
		if counts[d] > bestN {
			bestN = counts[d]
			best = d
		}
	}
	if bestN <= 0 {
		return ','
	}
	return best
}

func delimiterLabel(d rune) string {
	switch d {
	case ';':
		return "semicolon"
	case '\t':
		return "tab"
	case '|':
		return "pipe"
	default:
		return "comma"
	}
}
