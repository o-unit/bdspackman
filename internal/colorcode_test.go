package internal

import "testing"

func TestStripMinecraftCodes(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"no codes", "Plain Name", "Plain Name"},
		{"color codes", "§eVanilla Hammers §l§6[BP] §r- §a§o(Compatibility with Achievements)", "Vanilla Hammers [BP] - (Compatibility with Achievements)"},
		{"mixed codes", "Dimz's Armor HUD §7v1.0.2 §5RP§r ## Do not translate", "Dimz's Armor HUD v1.0.2 RP ## Do not translate"},
		{"uppercase codes", "§EYellow §LBold", "Yellow Bold"},
		{"obfuscated removed", "§kHidden §rText", "Hidden Text"},
		{"unknown code removed", "A§hB", "AB"},
		{"adjacent codes", "§l§6§oX", "X"},
		{"trailing section kept", "Name§", "Name§"},
		{"only codes", "§l§r", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stripMinecraftCodes(tt.input); got != tt.want {
				t.Fatalf("stripMinecraftCodes(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
