// Package vault provides the core vault data structure and operations.
// The vault is an age-encrypted JSON document that stores all secrets
// from all projects. It is decrypted into memory, operated on, then
// re-encrypted and written back atomically.
package vault

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gofrs/flock"
	"github.com/hariharen9/envault/internal/crypto"
)

// SchemaVersion is the current vault schema version.
const SchemaVersion = 2

// Vault represents the top-level vault data structure.
type Vault struct {
	Version   int                `json:"version"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
	Projects  map[string]*Project `json:"projects"`
	Metadata  VaultMetadata      `json:"metadata"`
}

// VaultMetadata contains vault-level metadata.
type VaultMetadata struct {
	MachineID      string `json:"machine_id"`
	EnvaultVersion string `json:"envault_version"`
	OS             string `json:"os"`
	Arch           string `json:"arch"`
}

// VaultManager handles vault operations with encryption and file locking.
type VaultManager struct {
	path     string
	lockPath string
	fileLock *flock.Flock
	mu       sync.Mutex
}

// NewVaultManager creates a new VaultManager for the given vault path.
func NewVaultManager(vaultPath string) *VaultManager {
	return &VaultManager{
		path:     vaultPath,
		lockPath: vaultPath + ".lock",
		fileLock: flock.New(vaultPath + ".lock"),
	}
}

// DefaultVaultPath returns the default vault file path: ~/.envault/vault.age
func DefaultVaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not determine home directory: %w", err)
	}
	return filepath.Join(home, ".envault", "vault.age"), nil
}

// DefaultVaultDir returns the default vault directory: ~/.envault/
func DefaultVaultDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not determine home directory: %w", err)
	}
	return filepath.Join(home, ".envault"), nil
}

// Exists checks if the vault file exists on disk.
func (vm *VaultManager) Exists() bool {
	_, err := os.Stat(vm.path)
	return err == nil
}

// Path returns the vault file path.
func (vm *VaultManager) Path() string {
	return vm.path
}

// Create creates a new empty vault and encrypts it with the given identity.
func (vm *VaultManager) Create(encryptor crypto.Encryptor) error {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	// Ensure directory exists
	dir := filepath.Dir(vm.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("could not create vault directory: %w", err)
	}

	hostname, _ := os.Hostname()
	username := os.Getenv("USER")
	if username == "" {
		username = os.Getenv("USERNAME")
	}

	vault := &Vault{
		Version:   SchemaVersion,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Projects:  make(map[string]*Project),
		Metadata: VaultMetadata{
			MachineID:      fmt.Sprintf("%s@%s", username, hostname),
			EnvaultVersion: "0.1.0",
			OS:             osName(),
			Arch:           archName(),
		},
	}

	return vm.saveVault(vault, encryptor)
}

// Open decrypts and loads the vault from disk.
func (vm *VaultManager) Open(decryptor crypto.Decryptor) (*Vault, error) {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	data, err := os.ReadFile(vm.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("vault not found at %s. Run 'envault init' to create one", vm.path)
		}
		return nil, fmt.Errorf("could not read vault: %w", err)
	}

	plaintext, err := decryptor.Decrypt(data)
	if err != nil {
		return nil, fmt.Errorf("could not decrypt vault: %w", err)
	}

	var vault Vault
	if err := json.Unmarshal(plaintext, &vault); err != nil {
		return nil, fmt.Errorf("vault data is corrupt (invalid JSON): %w", err)
	}

	if vault.Version > SchemaVersion {
		return nil, fmt.Errorf("vault schema version %d is newer than this version of envault (supports up to v%d). Please upgrade envault", vault.Version, SchemaVersion)
	}

	if vault.Projects == nil {
		vault.Projects = make(map[string]*Project)
	}

	// Zero out the plaintext buffer
	for i := range plaintext {
		plaintext[i] = 0
	}

	return &vault, nil
}

// Save encrypts and writes the vault to disk atomically.
func (vm *VaultManager) Save(vault *Vault, encryptor crypto.Encryptor) error {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	return vm.saveVault(vault, encryptor)
}

// SaveWithLock acquires a file lock, then saves. Use for concurrent safety.
func (vm *VaultManager) SaveWithLock(vault *Vault, encryptor crypto.Encryptor) error {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	locked, err := vm.fileLock.TryLock()
	if err != nil {
		return fmt.Errorf("could not acquire vault lock: %w", err)
	}
	if !locked {
		return fmt.Errorf("vault is locked by another envault process. If this is unexpected, remove %s", vm.lockPath)
	}
	defer vm.fileLock.Unlock()

	return vm.saveVault(vault, encryptor)
}

// saveVault performs the actual encrypt + atomic write.
func (vm *VaultManager) saveVault(vault *Vault, encryptor crypto.Encryptor) error {
	vault.UpdatedAt = time.Now().UTC()

	data, err := json.MarshalIndent(vault, "", "  ")
	if err != nil {
		return fmt.Errorf("could not serialize vault: %w", err)
	}

	encrypted, err := encryptor.Encrypt(data)
	if err != nil {
		// Zero out plaintext
		for i := range data {
			data[i] = 0
		}
		return fmt.Errorf("could not encrypt vault: %w", err)
	}

	// Zero out plaintext
	for i := range data {
		data[i] = 0
	}

	// Atomic write: write to temp, then rename
	tmpPath := vm.path + ".tmp"
	if err := os.WriteFile(tmpPath, encrypted, 0600); err != nil {
		return fmt.Errorf("could not write vault: %w", err)
	}

	if err := os.Rename(tmpPath, vm.path); err != nil {
		// Clean up temp file on failure
		os.Remove(tmpPath)
		return fmt.Errorf("could not finalize vault write: %w", err)
	}

	return nil
}

// Backup creates a backup of the vault file at vault.age.bak
func (vm *VaultManager) Backup() error {
	if !vm.Exists() {
		return nil
	}

	data, err := os.ReadFile(vm.path)
	if err != nil {
		return fmt.Errorf("could not read vault for backup: %w", err)
	}

	bakPath := vm.path + ".bak"
	if err := os.WriteFile(bakPath, data, 0600); err != nil {
		return fmt.Errorf("could not write vault backup: %w", err)
	}

	return nil
}

// Stats returns basic vault statistics.
func (v *Vault) Stats() (projects, files, snapshots int) {
	projects = len(v.Projects)
	for _, p := range v.Projects {
		for _, env := range p.Environments {
			for _, f := range env.Files {
				files++
				snapshots += len(f.Snapshots)
			}
		}
	}
	return
}

// osName returns the current OS name.
func osName() string {
	switch os := os.Getenv("GOOS"); os {
	case "":
		// Fallback to runtime detection
		return "unknown"
	default:
		return os
	}
}

// archName returns the current architecture.
func archName() string {
	switch arch := os.Getenv("GOARCH"); arch {
	case "":
		return "unknown"
	default:
		return arch
	}
}
