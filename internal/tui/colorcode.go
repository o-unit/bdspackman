package tui

import (
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"
)

// minecraftCodeToANSI maps Minecraft § codes (lowercase) to ANSI SGR sequences.
//
// Color codes are mapped to the standard 16-color ANSI palette.
// §g (minecoin_gold, Bedrock exclusive) has no distinct 16-color equivalent
// and is mapped to the same yellow as §6 (gold).
//
// §k (Obfuscated) cannot be reproduced in a terminal, so it is intentionally
// omitted from this map and stripped by convertMinecraftCodes.
var minecraftCodeToANSI = map[rune]string{
	// Color codes
	'0': "\x1b[30m", // Black
	'1': "\x1b[34m", // Dark blue
	'2': "\x1b[32m", // Dark green
	'3': "\x1b[36m", // Dark aqua
	'4': "\x1b[31m", // Dark red
	'5': "\x1b[35m", // Dark purple
	'6': "\x1b[33m", // Gold
	'7': "\x1b[37m", // Gray
	'8': "\x1b[90m", // Dark gray
	'9': "\x1b[94m", // Blue
	'a': "\x1b[92m", // Green
	'b': "\x1b[96m", // Aqua
	'c': "\x1b[91m", // Red
	'd': "\x1b[95m", // Light purple
	'e': "\x1b[93m", // Yellow
	'f': "\x1b[97m", // White
	'g': "\x1b[33m", // Minecoin gold (Bedrock exclusive)

	// Formatting codes
	'l': "\x1b[1m", // Bold
	'm': "\x1b[9m", // Strikethrough
	'n': "\x1b[4m", // Underline
	'o': "\x1b[3m", // Italic
	'r': "\x1b[0m", // Reset
}

// convertMinecraftCodes converts Minecraft § color and formatting codes in s
// to ANSI escape sequences so terminals render the intended colors.
//
// Code letters are matched case-insensitively. Unknown codes (including §k
// Obfuscated, which cannot be reproduced in a terminal) are removed.
// A trailing § with no following code character is kept as-is.
//
// When any ANSI sequence is produced, a reset sequence is appended at the end
// so the color state does not leak into subsequent cells or rows.
func convertMinecraftCodes(s string) string {
	if !strings.ContainsRune(s, '§') {
		return s
	}

	var b strings.Builder
	b.Grow(len(s))

	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r != '§' {
			b.WriteRune(r)
			continue
		}

		// Trailing § without a code character: keep it literally.
		if i+1 >= len(runes) {
			b.WriteRune(r)
			continue
		}

		code := unicode.ToLower(runes[i+1])
		if seq, ok := minecraftCodeToANSI[code]; ok {
			b.WriteString(seq)
		}
		// Known-but-unreproducible (§k) and unknown codes are dropped.
		i++
	}

	result := b.String()

	// ANSI シーケンスを生成した場合、末尾にリセットを付けてカラー状態が
	// 後続のセルや行に漏れないようにする。
	if strings.Contains(result, "\x1b[") {
		result += "\x1b[0m"
	}

	return result
}

// padAnsiRight pads s with spaces to width, measuring the printable width
// (ANSI escape sequences are invisible and not counted).
func padAnsiRight(s string, width int) string {
	w := ansi.StringWidth(s)
	if w >= width {
		return s
	}
	return s + strings.Repeat(" ", width-w)
}
