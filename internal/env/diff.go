package env

// DiffResult represents the diff between two env file versions.
type DiffResult struct {
	Added   []DiffEntry // Keys present in new but not in old
	Changed []DiffEntry // Keys present in both but with different values
	Removed []DiffEntry // Keys present in old but not in new
}

// DiffEntry represents a single change in a diff.
type DiffEntry struct {
	Key      string
	OldValue string
	NewValue string
}

// HasChanges returns true if there are any differences.
func (d *DiffResult) HasChanges() bool {
	return len(d.Added) > 0 || len(d.Changed) > 0 || len(d.Removed) > 0
}

// TotalChanges returns the total number of changes.
func (d *DiffResult) TotalChanges() int {
	return len(d.Added) + len(d.Changed) + len(d.Removed)
}

// Diff compares two env file contents and returns the differences.
// "old" is typically the vault version, "new" is the local version.
func Diff(oldContent, newContent string) *DiffResult {
	oldParsed := Parse(oldContent)
	newParsed := Parse(newContent)

	return DiffParsed(oldParsed, newParsed)
}

// DiffParsed compares two parsed env files.
func DiffParsed(old, new *ParsedEnv) *DiffResult {
	result := &DiffResult{}

	// Find added and changed keys
	for _, entry := range new.Entries {
		oldVal, exists := old.Lookup[entry.Key]
		if !exists {
			result.Added = append(result.Added, DiffEntry{
				Key:      entry.Key,
				NewValue: entry.Value,
			})
		} else if oldVal != entry.Value {
			result.Changed = append(result.Changed, DiffEntry{
				Key:      entry.Key,
				OldValue: oldVal,
				NewValue: entry.Value,
			})
		}
	}

	// Find removed keys
	for _, entry := range old.Entries {
		if _, exists := new.Lookup[entry.Key]; !exists {
			result.Removed = append(result.Removed, DiffEntry{
				Key:      entry.Key,
				OldValue: entry.Value,
			})
		}
	}

	return result
}
