package match

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Status string

const (
	Live     Status = "live"
	Upcoming Status = "upcoming"
	Finished Status = "finished"
)

type Match struct {
	ID        string    `json:"id"`
	HomeTeam  string    `json:"home_team"`
	AwayTeam  string    `json:"away_team"`
	League    string    `json:"league"`
	Status    Status    `json:"status"`
	StreamURL string    `json:"stream_url,omitempty"`
	StartTime time.Time `json:"start_time"`
	ScoreHome int       `json:"score_home"`
	ScoreAway int       `json:"score_away"`
}

type Store struct {
	mu   sync.RWMutex
	data map[string]*Match
	file string
}

func NewStore(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{
		data: make(map[string]*Match),
		file: filepath.Join(dir, "matches.json"),
	}
	_ = s.load()
	return s, nil
}

func (s *Store) All() []*Match {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Match, 0, len(s.data))
	for _, m := range s.data {
		out = append(out, m)
	}
	return out
}

func (s *Store) Get(id string) (*Match, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m, ok := s.data[id]
	return m, ok
}

func (s *Store) Put(m *Match) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if m.ID == "" {
		m.ID = fmt.Sprintf("%d", time.Now().UnixNano())
	}
	s.data[m.ID] = m
	return s.persist()
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, id)
	return s.persist()
}

func (s *Store) persist() error {
	b, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.file, b, 0o644)
}

func (s *Store) load() error {
	b, err := os.ReadFile(s.file)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, &s.data)
}
