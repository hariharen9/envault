// Package env provides .env file discovery, parsing, diffing, and redaction.
package env

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// DefaultScanPatterns defines the default file patterns to scan for.
var DefaultScanPatterns = []string{
	".env",
	".env.*",
	".env.local",
	".env.*.local",
}

// DefaultExcludePatterns defines patterns that are never pushed.
var DefaultExcludePatterns = []string{
	".env.example",
	".env.sample",
	".env.test",
	".env.template",
}

// ScannedFile represents a discovered .env file.
type ScannedFile struct {
	Path     string // Full path to the file
	Filename string // Just the filename (e.g., ".env.local")
	Size     int64  // File size in bytes
	Content  string // File content
}

// Scanner discovers .env files in a directory.
type Scanner struct {
	dir             string
	patterns        []string
	excludePatterns []string
}

// NewScanner creates a new file scanner.
func NewScanner(dir string, patterns, excludePatterns []string) *Scanner {
	if patterns == nil {
		patterns = DefaultScanPatterns
	}
	if excludePatterns == nil {
		excludePatterns = DefaultExcludePatterns
	}
	return &Scanner{
		dir:             dir,
		patterns:        patterns,
		excludePatterns: excludePatterns,
	}
}

// Scan discovers .env files in the directory.
func (s *Scanner) Scan() ([]*ScannedFile, error) {
	var files []*ScannedFile
	seen := make(map[string]bool)

	for _, pattern := range s.patterns {
		matches, err := filepath.Glob(filepath.Join(s.dir, pattern))
		if err != nil {
			continue
		}

		for _, match := range matches {
			filename := filepath.Base(match)

			// Skip excluded patterns
			if s.isExcluded(filename) {
				continue
			}

			// Skip duplicates
			if seen[filename] {
				continue
			}
			seen[filename] = true

			info, err := os.Stat(match)
			if err != nil {
				continue
			}

			// Skip directories
			if info.IsDir() {
				continue
			}

			// Follow symlinks
			realPath, err := filepath.EvalSymlinks(match)
			if err != nil {
				realPath = match
			}

			content, err := os.ReadFile(realPath)
			if err != nil {
				return nil, fmt.Errorf("could not read %s: %w", filename, err)
			}

			files = append(files, &ScannedFile{
				Path:     match,
				Filename: filename,
				Size:     info.Size(),
				Content:  string(content),
			})
		}
	}

	// Sort by filename for consistent ordering
	sort.Slice(files, func(i, j int) bool {
		return files[i].Filename < files[j].Filename
	})

	return files, nil
}

// ScanSpecificFiles scans for specific files by glob pattern.
func (s *Scanner) ScanSpecificFiles(glob string) ([]*ScannedFile, error) {
	scanner := NewScanner(s.dir, []string{glob}, s.excludePatterns)
	return scanner.Scan()
}

func (s *Scanner) isExcluded(filename string) bool {
	for _, pattern := range s.excludePatterns {
		matched, err := filepath.Match(pattern, filename)
		if err == nil && matched {
			return true
		}
	}
	return false
}

// MapFilenameToEnvironment maps a .env filename to its environment name.
func MapFilenameToEnvironment(filename string) string {
	switch filename {
	case ".env":
		return "default"
	case ".env.local":
		return "default" // local files go to default env
	default:
		// Strip .env. prefix
		name := strings.TrimPrefix(filename, ".env.")
		// Handle .local suffix
		name = strings.TrimSuffix(name, ".local")
		if name != "" {
			return name
		}
		return "default"
	}
}

// FormatSize formats a byte size as a human-readable string.
func FormatSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
