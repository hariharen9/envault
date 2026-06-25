package identity

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// ParsePackageJSONName reads the "name" field from a package.json file.
func ParsePackageJSONName(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	var pkg struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return "", fmt.Errorf("invalid package.json: %w", err)
	}

	if pkg.Name == "" {
		return "", fmt.Errorf("package.json has no name field")
	}

	return pkg.Name, nil
}

// ParseGoModModule reads the module path from a go.mod file.
func ParseGoModModule(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			module := strings.TrimPrefix(line, "module ")
			module = strings.TrimSpace(module)
			if module != "" {
				return module, nil
			}
		}
	}

	return "", fmt.Errorf("go.mod has no module declaration")
}

// ParseCargoTomlName reads the package name from a Cargo.toml file.
func ParseCargoTomlName(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	// Simple TOML parsing for [package] name = "..."
	lines := strings.Split(string(data), "\n")
	inPackage := false
	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "[package]" {
			inPackage = true
			continue
		}

		if strings.HasPrefix(line, "[") && line != "[package]" {
			inPackage = false
			continue
		}

		if inPackage && strings.HasPrefix(line, "name") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				name := strings.TrimSpace(parts[1])
				name = strings.Trim(name, "\"'")
				if name != "" {
					return name, nil
				}
			}
		}
	}

	return "", fmt.Errorf("Cargo.toml has no package name")
}

// ParsePyProjectName reads the project name from a pyproject.toml file.
func ParsePyProjectName(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	// Simple TOML parsing for [project] name = "..."
	lines := strings.Split(string(data), "\n")
	inProject := false
	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "[project]" {
			inProject = true
			continue
		}

		if strings.HasPrefix(line, "[") && line != "[project]" {
			inProject = false
			continue
		}

		if inProject && strings.HasPrefix(line, "name") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				name := strings.TrimSpace(parts[1])
				name = strings.Trim(name, "\"'")
				if name != "" {
					return name, nil
				}
			}
		}
	}

	// Also try setup.cfg
	setupCfg := strings.Replace(path, "pyproject.toml", "setup.cfg", 1)
	return parseSetupCfgName(setupCfg)
}

// parseSetupCfgName reads the name from a setup.cfg file.
func parseSetupCfgName(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("no project name found")
	}

	lines := strings.Split(string(data), "\n")
	inMetadata := false
	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "[metadata]" {
			inMetadata = true
			continue
		}

		if strings.HasPrefix(line, "[") && line != "[metadata]" {
			inMetadata = false
			continue
		}

		if inMetadata && strings.HasPrefix(line, "name") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				name := strings.TrimSpace(parts[1])
				if name != "" {
					return name, nil
				}
			}
		}
	}

	return "", fmt.Errorf("no project name found")
}
