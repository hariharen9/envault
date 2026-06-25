package identity

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Manifest represents the contents of a .envault file.
type Manifest struct {
	ID   string
	Name string
}

// ReadManifest reads and parses a .envault file from the given directory.
func ReadManifest(dir string) (*Manifest, error) {
	path := filepath.Join(dir, ".envault")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	manifest := &Manifest{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch key {
		case "id":
			manifest.ID = value
		case "name":
			manifest.Name = value
		}
	}

	if manifest.ID == "" {
		return nil, fmt.Errorf(".envault file exists but has no id field")
	}

	return manifest, nil
}

// WriteManifest writes a .envault file to the given directory.
func WriteManifest(dir string, manifest *Manifest) error {
	path := filepath.Join(dir, ".envault")

	content := fmt.Sprintf(`# envault project identity
# Do not edit manually. Commit this file to git.
id=%s
name=%s
`, manifest.ID, manifest.Name)

	return os.WriteFile(path, []byte(content), 0644)
}

// ManifestExists checks if a .envault file exists in the given directory.
func ManifestExists(dir string) bool {
	path := filepath.Join(dir, ".envault")
	_, err := os.Stat(path)
	return err == nil
}

// RemoveManifest removes the .envault file from the given directory.
func RemoveManifest(dir string) error {
	path := filepath.Join(dir, ".envault")
	return os.Remove(path)
}
