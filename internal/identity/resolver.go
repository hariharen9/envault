// Package identity implements the 8-step project identity resolution chain.
// It determines a unique, stable identifier for the current project directory.
package identity

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Resolution represents a resolved project identity.
type Resolution struct {
	ID     string // The canonical project identifier
	Name   string // Human-friendly display name
	Method string // How the identity was resolved (for display)
	Stable bool   // Whether this identity is portable across machines
}

// Resolver resolves project identities from the current directory.
type Resolver struct {
	dir string
}

// NewResolver creates a new identity resolver for the given directory.
func NewResolver(dir string) *Resolver {
	return &Resolver{dir: dir}
}

// Resolve runs the 8-step identity resolution chain.
// Returns the first successful resolution.
func (r *Resolver) Resolve() (*Resolution, error) {
	steps := []struct {
		name string
		fn   func() (*Resolution, error)
	}{
		{"envault file", r.resolveFromEnvaultFile},
		{"git remote", r.resolveFromGitRemote},
		{"package.json", r.resolveFromPackageJSON},
		{"go.mod", r.resolveFromGoMod},
		{"Cargo.toml", r.resolveFromCargoToml},
		{"pyproject.toml", r.resolveFromPyProject},
		{"directory hash", r.resolveFromDirHash},
	}

	for _, step := range steps {
		res, err := step.fn()
		if err != nil {
			continue // Step failed, try next
		}
		if res != nil {
			res.ID = Normalize(res.ID)
			return res, nil
		}
	}

	return nil, fmt.Errorf("could not determine project identity")
}

// Step 1: .envault file in cwd
func (r *Resolver) resolveFromEnvaultFile() (*Resolution, error) {
	manifest, err := ReadManifest(r.dir)
	if err != nil {
		return nil, err
	}

	return &Resolution{
		ID:     manifest.ID,
		Name:   manifest.Name,
		Method: ".envault file",
		Stable: true,
	}, nil
}

// Step 2: git remote URL
func (r *Resolver) resolveFromGitRemote() (*Resolution, error) {
	remoteURL, err := GetGitRemoteURL(r.dir)
	if err != nil {
		return nil, err
	}

	id := NormalizeGitURL(remoteURL)
	name := deriveNameFromGitURL(id)

	return &Resolution{
		ID:     id,
		Name:   name,
		Method: "git remote",
		Stable: true,
	}, nil
}

// Step 3: package.json name
func (r *Resolver) resolveFromPackageJSON() (*Resolution, error) {
	name, err := ParsePackageJSONName(filepath.Join(r.dir, "package.json"))
	if err != nil {
		return nil, err
	}

	return &Resolution{
		ID:     "npm:" + name,
		Name:   name,
		Method: "package.json",
		Stable: true,
	}, nil
}

// Step 4: go.mod module path
func (r *Resolver) resolveFromGoMod() (*Resolution, error) {
	module, err := ParseGoModModule(filepath.Join(r.dir, "go.mod"))
	if err != nil {
		return nil, err
	}

	name := deriveNameFromModule(module)

	return &Resolution{
		ID:     "go:" + module,
		Name:   name,
		Method: "go.mod",
		Stable: true,
	}, nil
}

// Step 5: Cargo.toml name
func (r *Resolver) resolveFromCargoToml() (*Resolution, error) {
	name, err := ParseCargoTomlName(filepath.Join(r.dir, "Cargo.toml"))
	if err != nil {
		return nil, err
	}

	return &Resolution{
		ID:     "cargo:" + name,
		Name:   name,
		Method: "Cargo.toml",
		Stable: true,
	}, nil
}

// Step 6: pyproject.toml name
func (r *Resolver) resolveFromPyProject() (*Resolution, error) {
	name, err := ParsePyProjectName(filepath.Join(r.dir, "pyproject.toml"))
	if err != nil {
		return nil, err
	}

	return &Resolution{
		ID:     "python:" + name,
		Name:   name,
		Method: "pyproject.toml",
		Stable: true,
	}, nil
}

// Step 7: Directory path hash
func (r *Resolver) resolveFromDirHash() (*Resolution, error) {
	absDir, err := filepath.Abs(r.dir)
	if err != nil {
		return nil, err
	}

	hash := sha256.Sum256([]byte(absDir))
	hashStr := fmt.Sprintf("%x", hash)[:12]
	dirName := filepath.Base(absDir)

	return &Resolution{
		ID:     "dir:" + hashStr,
		Name:   dirName,
		Method: "directory hash",
		Stable: false,
	}, nil
}

// Normalize applies normalization rules to a project ID.
func Normalize(id string) string {
	id = strings.ToLower(id)
	id = strings.TrimPrefix(id, "https://")
	id = strings.TrimPrefix(id, "http://")
	id = strings.TrimPrefix(id, "git@")
	// Convert SSH-style : to /
	// git@github.com:user/repo → github.com/user/repo
	if idx := strings.Index(id, ":"); idx > 0 {
		prefix := id[:idx]
		suffix := id[idx+1:]
		// Only convert if prefix looks like a hostname (has a dot)
		if strings.Contains(prefix, ".") && !strings.HasPrefix(id, "npm:") &&
			!strings.HasPrefix(id, "go:") && !strings.HasPrefix(id, "cargo:") &&
			!strings.HasPrefix(id, "python:") && !strings.HasPrefix(id, "dir:") {
			id = prefix + "/" + suffix
		}
	}
	id = strings.TrimSuffix(id, ".git")
	id = strings.TrimSuffix(id, "/")
	return id
}

// NormalizeGitURL normalizes a git remote URL to a canonical form.
func NormalizeGitURL(url string) string {
	url = strings.TrimSpace(url)
	url = strings.ToLower(url)

	// Strip protocol
	url = strings.TrimPrefix(url, "https://")
	url = strings.TrimPrefix(url, "http://")
	url = strings.TrimPrefix(url, "ssh://")

	// Handle git@ SSH URLs
	if strings.HasPrefix(url, "git@") {
		url = strings.TrimPrefix(url, "git@")
		url = strings.Replace(url, ":", "/", 1)
	}

	// Strip .git suffix
	url = strings.TrimSuffix(url, ".git")
	url = strings.TrimSuffix(url, "/")

	return url
}

// deriveNameFromGitURL extracts a display name from a git remote URL.
func deriveNameFromGitURL(normalizedURL string) string {
	parts := strings.Split(normalizedURL, "/")
	if len(parts) >= 2 {
		return parts[len(parts)-1]
	}
	return normalizedURL
}

// deriveNameFromModule extracts a display name from a Go module path.
func deriveNameFromModule(module string) string {
	parts := strings.Split(module, "/")
	return parts[len(parts)-1]
}

// GetWorkingDir returns the absolute path of the current working directory.
func GetWorkingDir() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("could not determine working directory: %w", err)
	}
	return dir, nil
}
