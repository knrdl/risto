package main

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

var ErrEmptyItem = errors.New("item name must not be empty")

// Store manages the shopping list data files.
// Items are stored one per line in data/items.txt.
// Favorites are stored as a JSON object (name -> emoji) in data/favorites.json.
type Store struct {
	mu        sync.Mutex
	dataDir   string
	itemsPath string
	favPath   string
}

func NewStore(dataDir string) *Store {
	return &Store{
		dataDir:   dataDir,
		itemsPath: filepath.Join(dataDir, "items.txt"),
		favPath:   filepath.Join(dataDir, "favorites.json"),
	}
}

func (s *Store) GetItems() ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readItemsLocked()
}

func (s *Store) AddItem(name string) ([]string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrEmptyItem
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	items, err := s.readItemsLocked()
	if err != nil {
		return nil, err
	}
	items = append(items, name)
	return s.writeItemsLocked(items)
}

func (s *Store) RemoveItem(name string) ([]string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrEmptyItem
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	items, err := s.readItemsLocked()
	if err != nil {
		return nil, err
	}
	filtered := items[:0]
	for _, it := range items {
		if it != name {
			filtered = append(filtered, it)
		}
	}
	return s.writeItemsLocked(filtered)
}

// Clear removes all items with a single write and returns how many were removed.
func (s *Store) Clear() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	items, err := s.readItemsLocked()
	if err != nil {
		return 0, err
	}
	_, err = s.writeItemsLocked([]string{})
	return len(items), err
}

func (s *Store) GetFavorites() (map[string]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	b, err := os.ReadFile(s.favPath)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	favs := map[string]string{}
	if err := json.Unmarshal(b, &favs); err != nil {
		return nil, err
	}
	if favs == nil {
		favs = map[string]string{}
	}
	return favs, nil
}

func (s *Store) readItemsLocked() ([]string, error) {
	b, err := os.ReadFile(s.itemsPath)
	if errors.Is(err, os.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	items := []string{}
	for _, line := range strings.Split(string(b), "\n") {
		if line = strings.TrimSuffix(line, "\r"); line != "" {
			items = append(items, line)
		}
	}
	return normalize(items), nil
}

// normalize sorts case-insensitively and removes exact duplicates.
func normalize(items []string) []string {
	sort.SliceStable(items, func(i, j int) bool {
		return strings.ToLower(items[i]) < strings.ToLower(items[j])
	})
	deduped := items[:0]
	seen := make(map[string]struct{}, len(items))
	for _, it := range items {
		if _, exists := seen[it]; exists {
			continue
		}
		seen[it] = struct{}{}
		deduped = append(deduped, it)
	}
	return deduped
}

// writeItemsLocked writes via a temp file + rename so a crash mid-write
// cannot corrupt items.txt.
func (s *Store) writeItemsLocked(items []string) ([]string, error) {
	items = normalize(items)
	if err := os.MkdirAll(s.dataDir, 0755); err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(s.dataDir, ".items-*.tmp")
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := os.Remove(tmp.Name()); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("remove temporary items file %q: %v", tmp.Name(), err)
		}
	}()
	if _, err := tmp.WriteString(strings.Join(items, "\n")); err != nil {
		if closeErr := tmp.Close(); closeErr != nil {
			return nil, errors.Join(err, closeErr)
		}
		return nil, err
	}
	if err := tmp.Close(); err != nil {
		return nil, err
	}
	if err := os.Chmod(tmp.Name(), 0644); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp.Name(), s.itemsPath); err != nil {
		return nil, err
	}
	return items, nil
}
