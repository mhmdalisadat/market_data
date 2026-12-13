package tgju

import (
	"fmt"
	"strings"
	"unicode"
)

var persianDigits = map[rune]rune{
	'۰': '0', '۱': '1', '۲': '2', '۳': '3', '۴': '4',
	'۵': '5', '۶': '6', '۷': '7', '۸': '8', '۹': '9',
	'٠': '0', '١': '1', '٢': '2', '٣': '3', '٤': '4',
	'٥': '5', '٦': '6', '٧': '7', '٨': '8', '٩': '9',
}

func normalizeNumber(raw string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		if mapped, ok := persianDigits[r]; ok {
			b.WriteRune(mapped)
			continue
		}
		if r == ',' || r == '٬' || r == ' ' || r == '\u00a0' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// ParseDecimal converts a TGJU price string into an integer and decimal scale.
// Example: "47,753.35" -> 4775335, scale 2.
func ParseDecimal(raw string) (int64, int, error) {
	s := normalizeNumber(raw)
	if s == "" {
		return 0, 0, fmt.Errorf("empty price")
	}
	if strings.HasPrefix(s, "-") {
		return 0, 0, fmt.Errorf("negative price")
	}
	parts := strings.Split(s, ".")
	if len(parts) > 2 {
		return 0, 0, fmt.Errorf("malformed price %q", raw)
	}
	intPart := parts[0]
	frac := ""
	if len(parts) == 2 {
		frac = parts[1]
	}
	if intPart == "" {
		intPart = "0"
	}
	for _, r := range intPart + frac {
		if !unicode.IsDigit(r) {
			return 0, 0, fmt.Errorf("malformed price %q", raw)
		}
	}
	scale := len(frac)
	digits := strings.TrimLeft(intPart+frac, "0")
	if digits == "" {
		return 0, 0, fmt.Errorf("non-positive price")
	}
	var value int64
	for _, r := range digits {
		value = value*10 + int64(r-'0')
		if value < 0 {
			return 0, 0, fmt.Errorf("price overflow")
		}
	}
	return value, scale, nil
}
