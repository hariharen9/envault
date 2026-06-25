package sync

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// LocalBackend syncs the vault to a local path (USB drive, NAS, etc.).
type LocalBackend struct {
	path string
}

// NewLocalBackend creates a new local path sync backend.
func NewLocalBackend(path string) *LocalBackend {
	return &LocalBackend{path: path}
}

func (l *LocalBackend) Name() string {
	return "local"
}

func (l *LocalBackend) Configure(config map[string]string) error {
	if v, ok := config["path"]; ok {
		l.path = v
	}
	return nil
}

func (l *LocalBackend) Push(vaultPath string) error {
	data, err := os.ReadFile(vaultPath)
	if err != nil {
		return fmt.Errorf("could not read vault: %w", err)
	}

	// Ensure directory exists
	dir := filepath.Dir(l.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("could not create sync directory: %w", err)
	}

	// Atomic write
	tmpPath := l.path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0600); err != nil {
		return fmt.Errorf("could not write to sync path: %w", err)
	}

	if err := os.Rename(tmpPath, l.path); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("could not finalize sync write: %w", err)
	}

	return nil
}

func (l *LocalBackend) Pull(vaultPath string) error {
	data, err := os.ReadFile(l.path)
	if err != nil {
		return fmt.Errorf("could not read from sync path: %w", err)
	}

	// Ensure directory exists
	dir := filepath.Dir(vaultPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("could not create vault directory: %w", err)
	}

	// Atomic write
	tmpPath := vaultPath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0600); err != nil {
		return fmt.Errorf("could not write vault: %w", err)
	}

	if err := os.Rename(tmpPath, vaultPath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("could not finalize vault write: %w", err)
	}

	return nil
}

func (l *LocalBackend) Status() (*SyncStatus, error) {
	status := &SyncStatus{
		Backend: "local",
	}

	info, err := os.Stat(l.path)
	if err != nil {
		status.Message = fmt.Sprintf("Sync path not found: %s", l.path)
		return status, nil
	}

	status.RemoteExists = true
	status.LastSync = info.ModTime()
	status.InSync = true
	status.Message = fmt.Sprintf("Synced to %s", l.path)
	return status, nil
}

// NewBackend creates a sync backend based on the backend name.
func NewBackend(name string, config map[string]string) (SyncBackend, error) {
	switch name {
	case "git":
		b := NewGitBackend(
			config["repo"],
			config["branch"],
			config["repo_path"],
			config["commit_message"],
		)
		return b, nil

	case "local":
		b := NewLocalBackend(config["local_path"])
		return b, nil

	case "":
		return nil, fmt.Errorf("no sync backend configured. Run 'envault sync setup'")

	default:
		return nil, fmt.Errorf("unknown sync backend: %s. Supported: git, local", name)
	}
}

// GetLastSyncTime returns the last sync time from a status check.
func GetLastSyncTime(backend SyncBackend) time.Time {
	if backend == nil {
		return time.Time{}
	}
	status, err := backend.Status()
	if err != nil || status == nil {
		return time.Time{}
	}
	return status.LastSync
}
