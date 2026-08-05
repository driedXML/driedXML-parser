package internal

import "unicode"

func isSpace(r byte) bool {
	return r == 0x09 || r == 0x20 || r == 0x0a || r == 0x0d
}

func isRuneSpace(r rune) bool {
	return r == 0x09 || r == 0x20 || r == 0x0a || r == 0x0d
}

func isNameStartChar(r rune) bool {
	return unicode.IsLetter(r)
}

func isNameChar(r rune) bool {
	return isNameStartChar(r) || '0' <= r && r <= '9' || r == '_' || r == '.' || r == '-'
}
