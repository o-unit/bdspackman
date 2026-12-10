package internal

import (
	"encoding/json"
	"fmt"
	"os"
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
		name, uuid, version, err := extractManifestFields(cleaned)
		if err != nil {
			return nil, fmt.Errorf("decode manifest: %w", err)
		}
		// Construct a minimal manifest from extracted fields
		manifest = Manifest{
			Header: ManifestHeader{
				Name:  name,
				UUID:  uuid,
				Version: version,
			},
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
// string when JSON parsing fails. It looks for "name", "uuid", and "version"
// fields using string search.
func extractManifestFields(text string) (name string, uuid string, version []uint32, err error) {
	// Find "name" field
	nameIdx := strings.Index(text, "\"name\"")
	if nameIdx < 0 {
		return "", "", nil, fmt.Errorf("manifest.header.name is missing")
	}
	// Find the colon after "name"
	colonIdx := strings.Index(text[nameIdx:], ":")
	if colonIdx < 0 {
		return "", "", nil, fmt.Errorf("manifest.header.name colon not found")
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
			return "", "", nil, fmt.Errorf("manifest.header.name value not closed")
		}
		end += start + 1
		name = text[start+1 : end-1]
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
		return name, "", nil, fmt.Errorf("manifest.header.uuid is missing")
	}
	colonIdx = strings.Index(text[uuidIdx:], ":")
	if colonIdx < 0 {
		return name, "", nil, fmt.Errorf("manifest.header.uuid colon not found")
	}
	colonIdx += uuidIdx
	start = colonIdx + 1
	for start < len(text) && (text[start] == ' ' || text[start] == '\t') {
		start++
	}
	if start < len(text) && text[start] == '"' {
		end := strings.Index(text[start+1:], "\"")
		if end < 0 {
			return name, "", nil, fmt.Errorf("manifest.header.uuid value not closed")
		}
		end += start + 1
		uuid = text[start+1 : end-1]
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
		return name, uuid, nil, fmt.Errorf("manifest.header.version is missing")
	}
	colonIdx = strings.Index(text[versionIdx:], ":")
	if colonIdx < 0 {
		return name, uuid, nil, fmt.Errorf("manifest.header.version colon not found")
	}
	colonIdx += versionIdx
	start = colonIdx + 1
	for start < len(text) && (text[start] == ' ' || text[start] == '\t') {
		start++
	}
	// Parse the version array [a, b, c]
	// Find opening bracket
	bracketStart := strings.Index(text[start:], "[")
	if bracketStart < 0 {
		return name, uuid, nil, fmt.Errorf("manifest.header.version bracket not found")
	}
	bracketStart += start
	// Find closing bracket
	bracketEnd := strings.Index(text[bracketStart:], "]")
	if bracketEnd < 0 {
		return name, uuid, nil, fmt.Errorf("manifest.header.version closing bracket not found")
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
			return name, uuid, nil, fmt.Errorf("manifest.header.version parse error: %v", err)
		}
		parts = append(parts, val)
	}

	if len(parts) != 3 {
		return name, uuid, nil, fmt.Errorf("manifest.header.version must contain 3 elements, got %d", len(parts))
	}
	version = parts

	return name, uuid, version, nil
}

// stripJSONCComments removes // line comments and /* block comments */
// from JSONC-style text, returning the cleaned content.
func stripJSONCComments(text string) string {
	var b strings.Builder
	inBlock := false
	for i := 0; i < len(text); {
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