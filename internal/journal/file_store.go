package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/wyw14/cry-139/internal/model"
)

type FileStore struct {
	mu   sync.Mutex
	path string
}

type ReadResult struct {
	Events     []model.Event
	BytesRead  int64
	Truncated  bool
	InvalidRow int
}

func OpenFileStore(path string) (*FileStore, error) {
	if path == "" {
		return nil, fmt.Errorf("journal path is required")
	}
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return nil, fmt.Errorf("create journal directory: %w", err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open journal: %w", err)
	}
	if err := file.Close(); err != nil {
		return nil, fmt.Errorf("close journal: %w", err)
	}
	return &FileStore{path: path}, nil
}

func (s *FileStore) Path() string {
	return s.path
}

func (s *FileStore) Append(event model.Event) error {
	if event.ID == "" || event.Type == "" || event.CampaignID == "" {
		return fmt.Errorf("event identity is incomplete")
	}
	encoded, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("encode event: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := os.OpenFile(s.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("append journal: %w", err)
	}
	defer file.Close()
	if _, err := file.Write(append(encoded, '\n')); err != nil {
		return fmt.Errorf("write journal: %w", err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("sync journal: %w", err)
	}
	return nil
}

func (s *FileStore) ReadAll() (ReadResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := os.Open(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return ReadResult{Events: []model.Event{}}, nil
	}
	if err != nil {
		return ReadResult{}, fmt.Errorf("read journal: %w", err)
	}
	defer file.Close()
	return decodeEvents(file)
}

func decodeEvents(reader io.Reader) (ReadResult, error) {
	result := ReadResult{Events: make([]model.Event, 0, 32)}
	scanner := bufio.NewScanner(reader)
	buffer := make([]byte, 64*1024)
	scanner.Buffer(buffer, 1024*1024)
	row := 0
	for scanner.Scan() {
		row++
		line := append([]byte(nil), scanner.Bytes()...)
		result.BytesRead += int64(len(line) + 1)
		if len(line) == 0 {
			continue
		}
		var event model.Event
		if err := json.Unmarshal(line, &event); err != nil {
			result.Truncated = true
			result.InvalidRow = row
			return result, fmt.Errorf("decode journal row %d: %w", row, err)
		}
		if event.ID == "" || event.CampaignID == "" || event.Type == "" {
			result.InvalidRow = row
			return result, fmt.Errorf("journal row %d has incomplete identity", row)
		}
		result.Events = append(result.Events, event)
	}
	if err := scanner.Err(); err != nil {
		return result, fmt.Errorf("scan journal: %w", err)
	}
	return result, nil
}

func (s *FileStore) Last(kind string) (model.Event, bool, error) {
	result, err := s.ReadAll()
	if err != nil {
		return model.Event{}, false, err
	}
	event, found := Latest(result.Events, kind)
	return event, found, nil
}

func (s *FileStore) Size() (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	info, err := os.Stat(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("stat journal: %w", err)
	}
	return info.Size(), nil
}

func (s *FileStore) Verify() error {
	result, err := s.ReadAll()
	if err != nil {
		return err
	}
	index := BuildCheckpointIndex(result.Events)
	return index.Validate()
}
