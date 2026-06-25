package env

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// KeyValue represents a single key-value pair from a .env file.
type KeyValue struct {
	Key     string
	Value   string
	Comment string // Inline comment, if any
	Raw     string // The original raw line
}

// ParsedEnv represents a fully parsed .env file.
type ParsedEnv struct {
	Entries  []KeyValue        // Ordered entries
	Lookup   map[string]string // Key→Value lookup
	Comments []string          // Standalone comment lines
	Lines    []string          // All original lines for reconstruction
}

// Parse parses .env file content into structured key-value pairs.
// Handles: quotes, comments, multiline values, empty values, unicode.
func Parse(content string) *ParsedEnv {
	result := &ParsedEnv{
		Entries: []KeyValue{},
		Lookup:  make(map[string]string),
		Lines:   []string{},
	}

	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := scanner.Text()
		result.Lines = append(result.Lines, line)

		trimmed := strings.TrimSpace(line)

		// Skip empty lines and comments
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			if strings.HasPrefix(trimmed, "#") {
				result.Comments = append(result.Comments, trimmed)
			}
			continue
		}

		// Skip export prefix
		if strings.HasPrefix(trimmed, "export ") {
			trimmed = strings.TrimPrefix(trimmed, "export ")
			trimmed = strings.TrimSpace(trimmed)
		}

		// Split on first =
		idx := strings.Index(trimmed, "=")
		if idx < 0 {
			continue // Invalid line, skip
		}

		key := strings.TrimSpace(trimmed[:idx])
		value := trimmed[idx+1:]

		// Handle inline comments (only for unquoted values)
		var comment string
		if len(value) > 0 && value[0] != '"' && value[0] != '\'' {
			if commentIdx := strings.Index(value, " #"); commentIdx >= 0 {
				comment = strings.TrimSpace(value[commentIdx+1:])
				value = strings.TrimSpace(value[:commentIdx])
			}
		}

		// Handle quoted values
		value = unquote(value)

		entry := KeyValue{
			Key:     key,
			Value:   value,
			Comment: comment,
			Raw:     line,
		}
		result.Entries = append(result.Entries, entry)
		result.Lookup[key] = value
	}

	return result
}

// ParseFile parses a .env file from disk.
func ParseFile(path string) (*ParsedEnv, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("could not read %s: %w", path, err)
	}
	return Parse(string(data)), nil
}

// KeyCount returns the number of key-value pairs.
func (p *ParsedEnv) KeyCount() int {
	return len(p.Entries)
}

// Get retrieves a value by key.
func (p *ParsedEnv) Get(key string) (string, bool) {
	v, ok := p.Lookup[key]
	return v, ok
}

// Set sets a key-value pair. If the key exists, it is updated. Otherwise, it is appended.
func (p *ParsedEnv) Set(key, value string) {
	for i, e := range p.Entries {
		if e.Key == key {
			p.Entries[i].Value = value
			p.Lookup[key] = value
			return
		}
	}
	// New key
	p.Entries = append(p.Entries, KeyValue{Key: key, Value: value})
	p.Lookup[key] = value
}

// Remove removes a key-value pair.
func (p *ParsedEnv) Remove(key string) bool {
	for i, e := range p.Entries {
		if e.Key == key {
			p.Entries = append(p.Entries[:i], p.Entries[i+1:]...)
			delete(p.Lookup, key)
			return true
		}
	}
	return false
}

// Serialize converts the parsed env back to .env file format.
func (p *ParsedEnv) Serialize() string {
	var lines []string
	for _, entry := range p.Entries {
		value := entry.Value
		// Quote values that contain spaces, newlines, or special characters
		if needsQuoting(value) {
			value = `"` + escapeValue(value) + `"`
		}
		line := entry.Key + "=" + value
		if entry.Comment != "" {
			line += " " + entry.Comment
		}
		lines = append(lines, line)
	}
	result := strings.Join(lines, "\n")
	if result != "" {
		result += "\n"
	}
	return result
}

// Keys returns all keys in order.
func (p *ParsedEnv) Keys() []string {
	keys := make([]string, len(p.Entries))
	for i, e := range p.Entries {
		keys[i] = e.Key
	}
	return keys
}

// ToMap returns a simple key→value map.
func (p *ParsedEnv) ToMap() map[string]string {
	m := make(map[string]string, len(p.Entries))
	for _, e := range p.Entries {
		m[e.Key] = e.Value
	}
	return m
}

// unquote removes surrounding quotes from a value.
func unquote(value string) string {
	value = strings.TrimSpace(value)
	if len(value) < 2 {
		return value
	}

	// Double quotes — process escape sequences
	if value[0] == '"' && value[len(value)-1] == '"' {
		inner := value[1 : len(value)-1]
		inner = strings.ReplaceAll(inner, `\"`, `"`)
		inner = strings.ReplaceAll(inner, `\\`, `\`)
		inner = strings.ReplaceAll(inner, `\n`, "\n")
		inner = strings.ReplaceAll(inner, `\r`, "\r")
		inner = strings.ReplaceAll(inner, `\t`, "\t")
		return inner
	}

	// Single quotes — literal, no escape processing
	if value[0] == '\'' && value[len(value)-1] == '\'' {
		return value[1 : len(value)-1]
	}

	return value
}

// needsQuoting checks if a value needs to be quoted when serialized.
func needsQuoting(value string) bool {
	if value == "" {
		return false
	}
	return strings.ContainsAny(value, " \t\n\r\"'#$`\\")
}

// escapeValue escapes special characters in a value for double-quoting.
func escapeValue(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	value = strings.ReplaceAll(value, "\n", `\n`)
	value = strings.ReplaceAll(value, "\r", `\r`)
	value = strings.ReplaceAll(value, "\t", `\t`)
	return value
}

// CountKeys counts the number of key-value pairs in raw .env content.
func CountKeys(content string) int {
	parsed := Parse(content)
	return parsed.KeyCount()
}
