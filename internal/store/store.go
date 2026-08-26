package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

var ErrMissing = errors.New("store: key missing")
var ErrReadOnly = errors.New("store: write rejected in maintenance mode")

type Store struct {
	mu         sync.RWMutex
	dir        string
	data       map[string][]byte
	failWrites bool
}

func New(dir string) (*Store, error) {
	if dir == "" {
		var err error
		dir, err = os.MkdirTemp("", "dredgeship-store-")
		if err != nil {
			return nil, err
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{dir: dir, data: map[string][]byte{}}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) Dir() string {
	return s.dir
}

func (s *Store) SetFailWrites(fail bool) {
	s.mu.Lock()
	s.failWrites = fail
	s.mu.Unlock()
}

func (s *Store) FailWrites() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.failWrites
}

func (s *Store) Put(key string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.putLocked(key, raw)
}

func (s *Store) putLocked(key string, raw []byte) error {
	if s.failWrites {
		return ErrReadOnly
	}
	s.data[key] = append([]byte(nil), raw...)
	path := s.keyPath(key)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (s *Store) Get(key string, out any) (bool, error) {
	s.mu.RLock()
	raw, ok := s.data[key]
	s.mu.RUnlock()
	if !ok {
		return false, nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) Has(key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.data[key]
	return ok
}

func (s *Store) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[key]; !ok {
		return ErrMissing
	}
	delete(s.data, key)
	return os.Remove(s.keyPath(key))
}

func (s *Store) Keys(prefix string) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var keys []string
	for key := range s.data {
		if strings.HasPrefix(key, prefix) {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys, nil
}

func (s *Store) keyPath(key string) string {
	return filepath.Join(s.dir, filepath.FromSlash(key))
}

func (s *Store) load() error {
	err := filepath.Walk(s.dir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(s.dir, path)
		if err != nil {
			return err
		}
		if strings.HasSuffix(rel, ".tmp") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		s.data[filepath.ToSlash(rel)] = raw
		return nil
	})
	if err != nil {
		return err
	}
	return nil
}
