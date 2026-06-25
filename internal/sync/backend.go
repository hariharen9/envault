// Package sync provides sync backend implementations for vault backup.
package sync

import "time"

// SyncBackend defines the interface for vault sync backends.
type SyncBackend interface {
	Name() string
	Push(vaultPath string) error
	Pull(vaultPath string) error
	Status() (*SyncStatus, error)
	Configure(config map[string]string) error
}

// SyncStatus represents the current sync state.
type SyncStatus struct {
	Backend      string    `json:"backend"`
	LastSync     time.Time `json:"last_sync"`
	RemoteExists bool      `json:"remote_exists"`
	InSync       bool      `json:"in_sync"`
	Message      string    `json:"message"`
}
