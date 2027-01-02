package utils

import "strings"

// FillString pads a string to the specified length with a padding character
func FillString(s string, length int, padding byte) string {
	if len(s) >= length {
		return s[:length]
	}
	return s + strings.Repeat(string(padding), length-len(s))
}

// TrimPadding removes padding characters from the end of a string
func TrimPadding(s string, padding string) string {
	return strings.TrimRight(s, padding)
}
