package opstate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// workingSetFile is the on-disk shape of the persisted session
// working-set record. Only the two ordered ID lists are stored;
// session-volatile state is deliberately omitted.
type workingSetFile struct {
	ActiveThreads  []string `json:"active_threads"`
	DormantThreads []string `json:"dormant_threads"`
}

// SaveWorkingSet persists Layer B/C membership to path through write,
// which must replace the file atomically. The caller supplies write so a
// backend's own atomic writer — its crash points and temp naming, which
// its recovery sweeps — covers this file like the rest of its home.
func SaveWorkingSet(path string, write func(path string, data []byte) error, activeThreads, dormantThreads []string) error {
	if path == "" {
		return errors.New("save working set: path is empty")
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(workingSetFile{
		ActiveThreads:  activeThreads,
		DormantThreads: dormantThreads,
	}); err != nil {
		return fmt.Errorf("save working set: encode: %w", err)
	}
	if err := write(path, buf.Bytes()); err != nil {
		return fmt.Errorf("save working set: %w", err)
	}
	return nil
}

// LoadWorkingSet reads the working-set record at path. A nonexistent file
// yields (nil, nil, nil) — the fresh-launch state. A present but
// malformed file yields an error.
func LoadWorkingSet(path string) (activeThreads, dormantThreads []string, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil, nil
		}
		return nil, nil, fmt.Errorf("load working set: %w", err)
	}
	var ws workingSetFile
	if err := json.Unmarshal(data, &ws); err != nil {
		return nil, nil, fmt.Errorf("load working set: parse %s: %w", path, err)
	}
	return ws.ActiveThreads, ws.DormantThreads, nil
}
