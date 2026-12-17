package internal

import "strings"

// stripMinecraftCodes removes Minecraft § color and formatting codes from s.
//
// A § and the following character are dropped together, matching the TUI's
// treatment of known, unknown, and §k codes. A trailing § without a following
// code character is kept literally.
func stripMinecraftCodes(s string) string {
	if !strings.ContainsRune(s, '§') {
		return s
	}

	var b strings.Builder
	b.Grow(len(s))

	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		if runes[i] != '§' {
			b.WriteRune(runes[i])
			continue
		}

		// Trailing § without a code character: keep it literally.
		if i+1 >= len(runes) {
			b.WriteRune('§')
			continue
		}

		// Drop the § and its code character.
		i++
	}

	return b.String()
}
