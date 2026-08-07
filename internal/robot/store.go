package robot

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sort"
	"sync"
	"time"
)

// ErrNotFound is returned when a robot or part lookup misses.
var ErrNotFound = errors.New("not found")

// newID generates a short random hex identifier. Good enough for an
// in-memory learning store; swap for a DB-generated ID (or a UUID lib)
// once this moves to Postgres.
func newID(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return prefix + "_" + hex.EncodeToString(b)
}

// Store is an in-memory, thread-safe collection of robots and their parts.
// It's intentionally the only place that knows the data is in-memory —
// handlers talk to it through the Repository interface, so swapping in
// PostgresStore later doesn't touch the HTTP layer.
//
// Its methods accept a context (to satisfy Repository) but ignore it —
// there's no I/O here to cancel or time out.
type Store struct {
	mu     sync.RWMutex
	robots map[string]*Robot
}

func NewStore() *Store {
	return &Store{robots: make(map[string]*Robot)}
}

func (s *Store) CreateRobot(ctx context.Context, name string) (*Robot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	r := &Robot{
		ID:        newID("robot"),
		Name:      name,
		CreatedAt: time.Now(),
		Parts:     []*Part{},
	}
	s.robots[r.ID] = r
	return r, nil
}

func (s *Store) ListRobots(ctx context.Context) ([]*Robot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]*Robot, 0, len(s.robots))
	for _, r := range s.robots {
		out = append(out, r)
	}
	// Map iteration order is random in Go; sort so both the JSON API and
	// the status website render robots in a stable, predictable order.
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, nil
}

func (s *Store) GetRobot(ctx context.Context, id string) (*Robot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	r, ok := s.robots[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

func (s *Store) DeleteRobot(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.robots[id]; !ok {
		return ErrNotFound
	}
	delete(s.robots, id)
	return nil
}

func (s *Store) AddPart(ctx context.Context, robotID string, partType PartType, name string) (*Part, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	r, ok := s.robots[robotID]
	if !ok {
		return nil, ErrNotFound
	}

	p := &Part{
		ID:        newID("part"),
		Type:      partType,
		Name:      name,
		Status:    StatusOK,
		CreatedAt: time.Now(),
	}
	r.Parts = append(r.Parts, p)
	return p, nil
}

func (s *Store) GetPart(ctx context.Context, robotID, partID string) (*Part, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	r, ok := s.robots[robotID]
	if !ok {
		return nil, ErrNotFound
	}
	for _, p := range r.Parts {
		if p.ID == partID {
			return p, nil
		}
	}
	return nil, ErrNotFound
}

// UpdatePartStatus updates a part's status in place and returns the updated part.
func (s *Store) UpdatePartStatus(ctx context.Context, robotID, partID string, status PartStatus) (*Part, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	r, ok := s.robots[robotID]
	if !ok {
		return nil, ErrNotFound
	}
	for _, p := range r.Parts {
		if p.ID == partID {
			p.Status = status
			return p, nil
		}
	}
	return nil, ErrNotFound
}

func (s *Store) DeletePart(ctx context.Context, robotID, partID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	r, ok := s.robots[robotID]
	if !ok {
		return ErrNotFound
	}
	for i, p := range r.Parts {
		if p.ID == partID {
			r.Parts = append(r.Parts[:i], r.Parts[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}
