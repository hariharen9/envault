package vault

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"time"

	"github.com/oklog/ulid/v2"
)

// Snapshot represents a point-in-time capture of a .env file's contents.
type Snapshot struct {
	ID       string    `json:"id"`
	PushedAt time.Time `json:"pushed_at"`
	PushedBy string    `json:"pushed_by"`
	Message  string    `json:"message,omitempty"`
	Content  string    `json:"content"`
	KeyCount int       `json:"key_count"`
	Checksum string    `json:"checksum"`
}

// CreateSnapshot creates a new snapshot for the given file content.
func CreateSnapshot(content string, keyCount int, message string) *Snapshot {
	// Generate ULID
	entropy := rand.New(rand.NewSource(time.Now().UnixNano()))
	id := ulid.MustNew(ulid.Timestamp(time.Now()), entropy)

	// Compute checksum
	hash := sha256.Sum256([]byte(content))
	checksum := fmt.Sprintf("sha256:%x", hash)

	// Get machine identity
	pushedBy := getMachineIdentity()

	return &Snapshot{
		ID:       id.String(),
		PushedAt: time.Now().UTC(),
		PushedBy: pushedBy,
		Message:  message,
		Content:  content,
		KeyCount: keyCount,
		Checksum: checksum,
	}
}

// PushSnapshot adds a new snapshot to a file, respecting the retention limit.
// New snapshots are prepended (newest first).
func (f *EnvFile) PushSnapshot(snap *Snapshot, maxSnapshots int) {
	// Prepend the new snapshot
	f.Snapshots = append([]*Snapshot{snap}, f.Snapshots...)

	// Enforce retention policy
	if maxSnapshots > 0 && len(f.Snapshots) > maxSnapshots {
		f.Snapshots = f.Snapshots[:maxSnapshots]
	}
}

// PruneSnapshots removes old snapshots beyond the retention limit.
// Returns the number of snapshots pruned.
func (f *EnvFile) PruneSnapshots(maxSnapshots int) int {
	if maxSnapshots <= 0 || len(f.Snapshots) <= maxSnapshots {
		return 0
	}

	pruned := len(f.Snapshots) - maxSnapshots
	f.Snapshots = f.Snapshots[:maxSnapshots]
	return pruned
}

// FindSnapshot finds a snapshot by ID (prefix match).
func (f *EnvFile) FindSnapshot(idPrefix string) *Snapshot {
	for _, s := range f.Snapshots {
		if s.ID == idPrefix || (len(idPrefix) >= 6 && len(s.ID) >= len(idPrefix) && s.ID[:len(idPrefix)] == idPrefix) {
			return s
		}
	}
	return nil
}

// ContentChanged checks if the given content differs from the latest snapshot.
func (f *EnvFile) ContentChanged(newContent string) bool {
	latest := f.LatestSnapshot()
	if latest == nil {
		return true
	}

	newHash := sha256.Sum256([]byte(newContent))
	newChecksum := fmt.Sprintf("sha256:%x", newHash)
	return newChecksum != latest.Checksum
}

// getMachineIdentity returns a string identifying the current machine.
func getMachineIdentity() string {
	username := getUsername()
	hostname := getHostname()
	return fmt.Sprintf("%s@%s", username, hostname)
}

func getUsername() string {
	for _, env := range []string{"USER", "USERNAME", "LOGNAME"} {
		if u := lookupEnv(env); u != "" {
			return u
		}
	}
	return "unknown"
}

func getHostname() string {
	if h := lookupHostname(); h != "" {
		return h
	}
	return "unknown"
}
