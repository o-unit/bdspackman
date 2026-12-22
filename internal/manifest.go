package internal

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// LoadManifest reads and parses a manifest.json file.
// It strips JSONC-style comments (// and /* */) before parsing
// to support manifests that contain comments not strictly allowed
// by the JSON specification.
func LoadManifest(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}

	// Strip JSONC-style comments before parsing
	cleaned := stripJSONCComments(string(data))

	var manifest Manifest

	// Try parsing the cleaned JSON
	if err := json.Unmarshal([]byte(cleaned), &manifest); err != nil {
		// JSON parsing failed (e.g., due to residual issues),
		// fall back to string extraction
		name, uuid, version, modules, err := extractManifestFields(cleaned)
		if err != nil {
			return nil, fmt.Errorf("decode manifest: %w", err)
		}
		// Construct a minimal manifest from extracted fields
		// Convert []string to []ManifestModule
		modModules := make([]ManifestModule, len(modules))
		for i, mod := range modules {
			modModules[i] = ManifestModule{Type: mod}
		}
		manifest = Manifest{
			Header: ManifestHeader{
				Name:    name,
				UUID:    uuid,
				Version: version,
			},
			Modules: modModules,
		}
	} else {
		// Parsed successfully on first attempt
	}

	if err := ValidateManifest(&manifest); err != nil {
		return nil, err
	}

	return &manifest, nil
}

// extractManifestFields extracts the required fields from a manifest
// string when JSON parsing fails. It looks for "name", "uuid", "version",
// and "modules" fields using string search.
func extractManifestFields(text string) (name string, uuid string, version []uint32, modules []string, err error) {
	// Find "name" field
	nameIdx := strings.Index(text, "\"name\"")
	if nameIdx < 0 {
		return "", "", nil, nil, fmt.Errorf("manifest.header.name is missing")
	}
	// Find the colon after "name"
	colonIdx := strings.Index(text[nameIdx:], ":")
	if colonIdx < 0 {
		return "", "", nil, nil, fmt.Errorf("manifest.header.name colon not found")
	}
	colonIdx += nameIdx
	// Skip whitespace
	start := colonIdx + 1
	for start < len(text) && (text[start] == ' ' || text[start] == '\t') {
		start++
	}
	// Find the closing quote
	if start < len(text) && text[start] == '"' {
		end := strings.Index(text[start+1:], "\"")
		if end < 0 {
			return "", "", nil, nil, fmt.Errorf("manifest.header.name value not closed")
		}
		end += start + 1
		name = text[start+1 : end]
	} else {
		// No quotes - find comma or brace
		end := start
		for end < len(text) && text[end] != ',' && text[end] != '}' && text[end] != '\n' {
			end++
		}
		name = text[start:end]
	}

	// Find "uuid" field
	uuidIdx := strings.Index(text, "\"uuid\"")
	if uuidIdx < 0 {
		return name, "", nil, nil, fmt.Errorf("manifest.header.uuid is missing")
	}
	colonIdx = strings.Index(text[uuidIdx:], ":")
	if colonIdx < 0 {
		return name, "", nil, nil, fmt.Errorf("manifest.header.uuid colon not found")
	}
	colonIdx += uuidIdx
	start = colonIdx + 1
	for start < len(text) && (text[start] == ' ' || text[start] == '\t') {
		start++
	}
	if start < len(text) && text[start] == '"' {
		end := strings.Index(text[start+1:], "\"")
		if end < 0 {
			return name, "", nil, nil, fmt.Errorf("manifest.header.uuid value not closed")
		}
		end += start + 1
		uuid = text[start+1 : end]
	} else {
		end := start
		for end < len(text) && text[end] != ',' && text[end] != '}' && text[end] != '\n' {
			end++
		}
		uuid = text[start:end]
	}

	// Find "version" field (must have 3 elements)
	versionIdx := strings.Index(text, "\"version\"")
	if versionIdx < 0 {
		return name, uuid, nil, nil, fmt.Errorf("manifest.header.version is missing")
	}
	colonIdx = strings.Index(text[versionIdx:], ":")
	if colonIdx < 0 {
		return name, uuid, nil, nil, fmt.Errorf("manifest.header.version colon not found")
	}
	colonIdx += versionIdx
	start = colonIdx + 1
	for start < len(text) && (text[start] == ' ' || text[start] == '\t') {
		start++
	}
	// Parse version: may be [a, b, c] array, a.b.c dotted, or "1.0.2" quoted string
	// Check for quoted string first (e.g., "1.0.2")
	if start < len(text) && text[start] == '"' {
		// Quoted string format: "1.0.2"
		end := strings.Index(text[start+1:], "\"")
		if end < 0 {
			return name, uuid, nil, nil, fmt.Errorf("manifest.header.version value not closed")
		}
		end += start + 1
		versionStr := text[start+1 : end]

		// Split by dot and parse each part
		var parts []uint32
		for _, part := range strings.Split(versionStr, ".") {
			var val uint32
			_, err := fmt.Sscanf(strings.TrimSpace(part), "%d", &val)
			if err != nil {
				return name, uuid, nil, nil, fmt.Errorf("manifest.header.version parse error: %v", err)
			}
			parts = append(parts, val)
		}

		if len(parts) != 3 {
			return name, uuid, nil, nil, fmt.Errorf("manifest.header.version must contain 3 elements in quoted format, got %d", len(parts))
		}
		version = parts
	} else {
		// Parse version in either [a, b, c] array format or a.b.c dotted format
		// Find opening bracket for array format
		bracketStart := strings.Index(text[start:], "[")
		if bracketStart >= 0 {
			// Array format: [a, b, c]
			bracketStart += start
			// Find closing bracket
			bracketEnd := strings.Index(text[bracketStart:], "]")
			if bracketEnd < 0 {
				return name, uuid, nil, nil, fmt.Errorf("manifest.header.version closing bracket not found")
			}
			bracketEnd += bracketStart

			// Extract the content between brackets
			inner := text[bracketStart+1 : bracketEnd]
			// Split by comma
			var parts []uint32
			for _, part := range strings.Split(inner, ",") {
				var val uint32
				_, err := fmt.Sscanf(strings.TrimSpace(part), "%d", &val)
				if err != nil {
					return name, uuid, nil, nil, fmt.Errorf("manifest.header.version parse error: %v", err)
				}
				parts = append(parts, val)
			}

			if len(parts) != 3 {
				return name, uuid, nil, nil, fmt.Errorf("manifest.header.version must contain 3 elements, got %d", len(parts))
			}
			version = parts
		} else {
			// Dotted format: a.b.c (e.g., 1.0.0)
			// Use regex to find the dotted version pattern \d+\.\d+\.\d+
			re := regexp.MustCompile(`(\d+)\.(\d+)\.(\d+)`)
			matches := re.FindStringSubmatch(text[start:])
			if matches == nil {
				return name, uuid, nil, nil, fmt.Errorf("manifest.header.version parse error: expected dotted format (a.b.c)")
			}
			// matches[0] = full match, matches[1], matches[2], matches[3] = capture groups
			var parts []uint32
			for i := 1; i <= 3; i++ {
				var val uint32
				_, err := fmt.Sscanf(matches[i], "%d", &val)
				if err != nil {
					return name, uuid, nil, nil, fmt.Errorf("manifest.header.version parse error: %v", err)
				}
				parts = append(parts, val)
			}

			if len(parts) != 3 {
				return name, uuid, nil, nil, fmt.Errorf("manifest.header.version must contain 3 elements in dotted format, got %d", len(parts))
			}
			version = parts
		}
	}

	// Extract "modules" field
	modules = extractModules(text)

	return name, uuid, version, modules, nil
}

// extractModules extracts the "type" from each module in the "modules" array.
// It looks for "modules":[{"type":"data",...},{"type":"resources",...}] pattern.
// Uses a simpler approach: find all "type":"..." patterns in the modules section.
func extractModules(text string) []string {
	var result []string
	// Find "modules" field
	modulesIdx := strings.Index(text, "\"modules\"")
	if modulesIdx < 0 {
		return result
	}
	// Find the colon after "modules"
	colonIdx := strings.Index(text[modulesIdx:], ":")
	if colonIdx < 0 {
		return result
	}
	colonIdx += modulesIdx
	// Skip whitespace
	start := colonIdx + 1
	for start < len(text) && (text[start] == ' ' || text[start] == '\t') {
		start++
	}
	// Find opening bracket
	bracketStart := strings.Index(text[start:], "[")
	if bracketStart < 0 {
		return result
	}
	bracketStart += start
	// Find closing bracket
	bracketEnd := strings.Index(text[bracketStart:], "]")
	if bracketEnd < 0 {
		return result
	}
	bracketEnd += bracketStart

	// Extract content between brackets
	inner := text[bracketStart+1 : bracketEnd]
	// Find all "type":"value" patterns in the inner string
	// Search for "type" followed by colon and quoted string
	searchFrom := 0
	for {
		// Find "type" field
		typeIdx := strings.Index(inner[searchFrom:], "\"type\"")
		if typeIdx < 0 {
			break
		}
		typeIdx += searchFrom
		// Find colon after "type"
		colonIdx := strings.Index(inner[typeIdx:], ":")
		if colonIdx < 0 {
			break
		}
		colonIdx += typeIdx
		// Skip whitespace
		start := colonIdx + 1
		for start < len(inner) && (inner[start] == ' ' || inner[start] == '\t') {
			start++
		}
		// Check for quoted string
		if start < len(inner) && inner[start] == '"' {
			end := strings.Index(inner[start+1:], "\"")
			if end < 0 {
				break
			}
			end += start + 1
			modType := inner[start+1 : end]
			result = append(result, modType)
			searchFrom = end + 1
		} else {
			// No quotes - just find until comma or brace
			end := start
			for end < len(inner) && inner[end] != ',' && inner[end] != '}' {
				end++
			}
			modType := inner[start:end]
			modType = strings.TrimSpace(modType)
			if modType != "" {
				result = append(result, modType)
			}
			searchFrom = end + 1
		}
	}
	return result
}

// stripJSONCComments removes // line comments and /* block comments */
// from JSONC-style text, returning the cleaned content.
//
// Comment markers inside JSON string literals (including escaped quotes
// such as \") are preserved so that values like URLs are not corrupted.
func stripJSONCComments(text string) string {
	var b strings.Builder
	inBlock := false
	inString := false
	for i := 0; i < len(text); {
		// Inside a string literal, only look for the closing quote and
		// escape sequences; // and /* have no special meaning here.
		if inString {
			if text[i] == '\\' && i+1 < len(text) {
				b.WriteByte(text[i])
				b.WriteByte(text[i+1])
				i += 2
				continue
			}
			if text[i] == '"' {
				inString = false
			}
			b.WriteByte(text[i])
			i++
			continue
		}
		if text[i] == '"' {
			inString = true
			b.WriteByte(text[i])
			i++
			continue
		}
		if inBlock {
			if i+1 < len(text) && text[i] == '*' && text[i+1] == '/' {
				inBlock = false
				i += 2
				continue
			}
			i++
			continue
		}
		if i+1 < len(text) && text[i] == '/' && text[i+1] == '*' {
			inBlock = true
			i += 2
			continue
		}
		if i+1 < len(text) && text[i] == '/' && text[i+1] == '/' {
			// Skip to end of line
			for i < len(text) && text[i] != '\n' {
				i++
			}
			continue
		}
		b.WriteByte(text[i])
		i++
	}
	// Get the part starting from {
	idx := strings.Index(b.String(), "{")
	if idx >= 0 {
		// Discard everything before the opening brace
		remaining := b.String()[idx:]
		b = strings.Builder{}
		b.WriteString(remaining)
	}
	// Replace all newlines with spaces to produce compact valid JSON.
	// This handles newlines between tokens and any that survived comment removal.
	result := strings.ReplaceAll(b.String(), "\n", " ")
	// Trim leading and trailing whitespace
	result = strings.TrimSpace(result)
	// Remove any leading newline that may have survived
	for len(result) > 0 && result[0] == '\n' {
		result = result[1:]
	}
	return result
}

// ValidateManifest validates the required fields of a manifest.
func ValidateManifest(m *Manifest) error {
	if m == nil {
		return fmt.Errorf("manifest is nil")
	}

	if m.Header.Name == "" {
		return fmt.Errorf("manifest.header.name is missing")
	}

	if m.Header.UUID == "" {
		return fmt.Errorf("manifest.header.uuid is missing")
	}

	if len(m.Header.Version) != 3 {
		return fmt.Errorf("manifest.header.version must contain 3 elements")
	}

	return nil
}
