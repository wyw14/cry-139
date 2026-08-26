package journal

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/wyw14/cry-139/internal/model"
)

type SnapshotStore struct {
	mu   sync.Mutex
	path string
}

type SnapshotEnvelope struct {
	Version  int                 `json:"version"`
	Checksum string              `json:"checksum"`
	State    model.RecoveryState `json:"state"`
}

func OpenSnapshotStore(path string) (*SnapshotStore, error) {
	if path == "" {
		return nil, fmt.Errorf("snapshot path is required")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create snapshot directory: %w", err)
	}
	return &SnapshotStore{path: path}, nil
}

func (s *SnapshotStore) Path() string {
	return s.path
}

func stateChecksum(state model.RecoveryState) (string, error) {
	encoded, err := json.Marshal(state)
	if err != nil {
		return "", fmt.Errorf("encode recovery state: %w", err)
	}
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:]), nil
}

func (s *SnapshotStore) Save(state model.RecoveryState) error {
	checksum, err := stateChecksum(state)
	if err != nil {
		return err
	}
	envelope := SnapshotEnvelope{Version: 1, Checksum: checksum, State: state}
	encoded, err := json.MarshalIndent(envelope, "", "  ")
	if err != nil {
		return fmt.Errorf("encode snapshot: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	temporary, err := os.CreateTemp(filepath.Dir(s.path), ".floatline-snapshot-*.tmp")
	if err != nil {
		return fmt.Errorf("create snapshot temporary: %w", err)
	}
	temporaryPath := temporary.Name()
	committed := false
	defer func() {
		if !committed {
			os.Remove(temporaryPath)
		}
	}()
	if err := temporary.Chmod(0o644); err != nil {
		temporary.Close()
		return fmt.Errorf("set snapshot mode: %w", err)
	}
	if _, err := temporary.Write(append(encoded, '\n')); err != nil {
		temporary.Close()
		return fmt.Errorf("write snapshot: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return fmt.Errorf("sync snapshot: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close snapshot: %w", err)
	}
	if err := os.Rename(temporaryPath, s.path); err != nil {
		return fmt.Errorf("publish snapshot: %w", err)
	}
	committed = true
	return nil
}

func (s *SnapshotStore) Load() (model.RecoveryState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	encoded, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return model.RecoveryState{}, os.ErrNotExist
	}
	if err != nil {
		return model.RecoveryState{}, fmt.Errorf("read snapshot: %w", err)
	}
	var envelope SnapshotEnvelope
	if err := json.Unmarshal(encoded, &envelope); err != nil {
		return model.RecoveryState{}, fmt.Errorf("decode snapshot: %w", err)
	}
	if envelope.Version != 1 {
		return model.RecoveryState{}, fmt.Errorf("unsupported snapshot version %d", envelope.Version)
	}
	checksum, err := stateChecksum(envelope.State)
	if err != nil {
		return model.RecoveryState{}, err
	}
	if checksum != envelope.Checksum {
		return model.RecoveryState{}, fmt.Errorf("snapshot checksum mismatch")
	}
	return envelope.State, nil
}

func (s *SnapshotStore) Exists() (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := os.Stat(s.path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, fmt.Errorf("stat snapshot: %w", err)
}
