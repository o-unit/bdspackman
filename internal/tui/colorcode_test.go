package tui

import (
	"strings"
	"testing"
)

// resetSeq is the ANSI reset sequence appended by convertMinecraftCodes
// when it produces any ANSI output.
const resetSeq = "\x1b[0m"

func TestConvertMinecraftCodesColorCodes(t *testing.T) {
	tests := []struct {
		code string
		want string
	}{
		{"§0", "\x1b[30m"}, // Black
		{"§1", "\x1b[34m"}, // Dark blue
		{"§2", "\x1b[32m"}, // Dark green
		{"§3", "\x1b[36m"}, // Dark aqua
		{"§4", "\x1b[31m"}, // Dark red
		{"§5", "\x1b[35m"}, // Dark purple
		{"§6", "\x1b[33m"}, // Gold
		{"§7", "\x1b[37m"}, // Gray
		{"§8", "\x1b[90m"}, // Dark gray
		{"§9", "\x1b[94m"}, // Blue
		{"§a", "\x1b[92m"}, // Green
		{"§b", "\x1b[96m"}, // Aqua
		{"§c", "\x1b[91m"}, // Red
		{"§d", "\x1b[95m"}, // Light purple
		{"§e", "\x1b[93m"}, // Yellow
		{"§f", "\x1b[97m"}, // White
		{"§g", "\x1b[33m"}, // Minecoin gold (Bedrock exclusive)
	}

	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			got := convertMinecraftCodes(tt.code + "X")
			if want := tt.want + "X" + resetSeq; got != want {
				t.Fatalf("convertMinecraftCodes(%q) = %q, want %q", tt.code+"X", got, want)
			}
		})
	}
}

func TestConvertMinecraftCodesFormattingCodes(t *testing.T) {
	tests := []struct {
		code string
		want string
	}{
		{"§l", "\x1b[1m"}, // Bold
		{"§m", "\x1b[9m"}, // Strikethrough
		{"§n", "\x1b[4m"}, // Underline
		{"§o", "\x1b[3m"}, // Italic
		{"§r", "\x1b[0m"}, // Reset
	}

	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			got := convertMinecraftCodes(tt.code + "X")
			if want := tt.want + "X" + resetSeq; got != want {
				t.Fatalf("convertMinecraftCodes(%q) = %q, want %q", tt.code+"X", got, want)
			}
		})
	}
}

func TestConvertMinecraftCodesObfuscatedRemoved(t *testing.T) {
	// §k (Obfuscated) cannot be reproduced in a terminal and must be removed.
	// No ANSI sequence is produced, so no trailing reset is appended.
	got := convertMinecraftCodes("§kX")
	if got != "X" {
		t.Fatalf("convertMinecraftCodes(%q) = %q, want %q", "§kX", got, "X")
	}
}

func TestConvertMinecraftCodesUppercase(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"§EX", "\x1b[93mX"}, // Yellow
		{"§LX", "\x1b[1mX"},  // Bold
		{"§RX", "\x1b[0mX"},  // Reset
		{"§GX", "\x1b[33mX"}, // Minecoin gold
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := convertMinecraftCodes(tt.input)
			if want := tt.want + resetSeq; got != want {
				t.Fatalf("convertMinecraftCodes(%q) = %q, want %q", tt.input, got, want)
			}
		})
	}
}

func TestConvertMinecraftCodesUnknownRemoved(t *testing.T) {
	tests := []string{
		"§hX",
		"§zX",
		"§QX",
		"§ X",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			got := convertMinecraftCodes(input)
			if got != "X" {
				t.Fatalf("convertMinecraftCodes(%q) = %q, want %q", input, got, "X")
			}
		})
	}
}

func TestConvertMinecraftCodesTrailingSection(t *testing.T) {
	// A trailing § without a code character is kept literally.
	got := convertMinecraftCodes("abc§")
	if got != "abc§" {
		t.Fatalf("convertMinecraftCodes(%q) = %q, want %q", "abc§", got, "abc§")
	}
}

func TestConvertMinecraftCodesNoCodes(t *testing.T) {
	tests := []string{
		"",
		"abc",
		"Vanilla Hammers [BP]",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			got := convertMinecraftCodes(input)
			if got != input {
				t.Fatalf("convertMinecraftCodes(%q) = %q, want %q", input, got, input)
			}
		})
	}
}

func TestConvertMinecraftCodesAdjacentCodes(t *testing.T) {
	// Adjacent codes are both applied (e.g. bold + gold).
	got := convertMinecraftCodes("§l§6[BP]")
	want := "\x1b[1m\x1b[33m[BP]" + resetSeq
	if got != want {
		t.Fatalf("convertMinecraftCodes(%q) = %q, want %q", "§l§6[BP]", got, want)
	}
}

func TestConvertMinecraftCodesResetClearsPrevious(t *testing.T) {
	// §r resets everything specified before it.
	got := convertMinecraftCodes("§l§6X§rY")
	want := "\x1b[1m\x1b[33mX\x1b[0mY" + resetSeq
	if got != want {
		t.Fatalf("convertMinecraftCodes(%q) = %q, want %q", "§l§6X§rY", got, want)
	}
}

func TestConvertMinecraftCodesTrailingResetPreventsLeak(t *testing.T) {
	// A name ending with an unreleased color code must be terminated with a
	// reset so the color does not leak into the next row.
	tests := []string{
		"§eVanilla Hammers",  // ends with yellow
		"§lBold Name",        // ends with bold
		"§a§oItalic Green",   // ends with green + italic
		"§rAlready Reset§eX", // ends with yellow after a reset
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			got := convertMinecraftCodes(input)
			if !strings.HasSuffix(got, resetSeq) {
				t.Fatalf("convertMinecraftCodes(%q) = %q, want suffix %q", input, got, resetSeq)
			}
		})
	}
}

func TestConvertMinecraftCodesExample(t *testing.T) {
	// Example from a real pack display name.
	input := "§eVanilla Hammers §l§6[BP] §r- §a§o(Compatibility with Achievements)"
	want := "\x1b[93mVanilla Hammers \x1b[1m\x1b[33m[BP] \x1b[0m- \x1b[92m\x1b[3m(Compatibility with Achievements)" + resetSeq

	got := convertMinecraftCodes(input)
	if got != want {
		t.Fatalf("convertMinecraftCodes(%q) = %q, want %q", input, got, want)
	}

	// The printable text must not contain any § codes.
	if strings.Contains(got, "§") {
		t.Fatalf("converted string still contains §: %q", got)
	}
}

func TestPadAnsiRight(t *testing.T) {
	tests := []struct {
		name  string
		input string
		width int
		want  string
	}{
		{
			name:  "plain string padded",
			input: "abc",
			width: 6,
			want:  "abc   ",
		},
		{
			name:  "exact width not padded",
			input: "abc",
			width: 3,
			want:  "abc",
		},
		{
			name:  "longer than width not truncated",
			input: "abcdef",
			width: 3,
			want:  "abcdef",
		},
		{
			name:  "ansi sequences not counted",
			input: "\x1b[93mabc\x1b[0m",
			width: 5,
			want:  "\x1b[93mabc\x1b[0m  ",
		},
		{
			name:  "zero width returns input",
			input: "abc",
			width: 0,
			want:  "abc",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := padAnsiRight(tt.input, tt.width)
			if got != tt.want {
				t.Fatalf("padAnsiRight(%q, %d) = %q, want %q", tt.input, tt.width, got, tt.want)
			}
		})
	}
}
