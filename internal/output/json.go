package output

import (
	"encoding/json"
	"fmt"
	"os"
)

// JSONResult is the standard JSON output structure.
type JSONResult struct {
	Command     string      `json:"command"`
	Success     bool        `json:"success"`
	Project     *JSONProject `json:"project,omitempty"`
	Environment string      `json:"environment,omitempty"`
	SnapshotID  string      `json:"snapshot_id,omitempty"`
	Files       []JSONFile  `json:"files,omitempty"`
	DurationMs  int64       `json:"duration_ms,omitempty"`
	Error       *string     `json:"error"`
	Data        interface{} `json:"data,omitempty"`
}

// JSONProject is the project info in JSON output.
type JSONProject struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// JSONFile is the file info in JSON output.
type JSONFile struct {
	Name      string `json:"name"`
	Keys      int    `json:"keys,omitempty"`
	SizeBytes int64  `json:"size_bytes,omitempty"`
}

// PrintJSON outputs the result as JSON to stdout.
func PrintJSON(result *JSONResult) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("could not marshal JSON: %w", err)
	}
	fmt.Fprintln(os.Stdout, string(data))
	return nil
}

// NewJSONResult creates a new JSON result.
func NewJSONResult(command string, success bool) *JSONResult {
	return &JSONResult{
		Command: command,
		Success: success,
	}
}

// SetError sets the error field.
func (r *JSONResult) SetError(err error) {
	if err != nil {
		errStr := err.Error()
		r.Error = &errStr
		r.Success = false
	}
}
