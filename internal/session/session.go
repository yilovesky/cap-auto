package session

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
)

type Store struct {
	mu       sync.RWMutex
	sessions map[string]string
}

func NewStore() *Store {
	return &Store{sessions: make(map[string]string)}
}

func (s *Store) Create(managementKey string) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	token := hex.EncodeToString(buf)

	s.mu.Lock()
	s.sessions[token] = managementKey
	s.mu.Unlock()

	return token, nil
}

func (s *Store) Has(token string) bool {
	if token == "" {
		return false
	}

	s.mu.RLock()
	_, ok := s.sessions[token]
	s.mu.RUnlock()
	return ok
}

func (s *Store) ManagementKey(token string) (string, bool) {
	s.mu.RLock()
	key, ok := s.sessions[token]
	s.mu.RUnlock()
	return key, ok
}
