package jobs

import (
	"context"
	"sync"
	"time"

	"github.com/bgrabski/cutting-solver/internal/model"
)

// Status represents the current state of a job.
type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusDone      Status = "done"
	StatusFailed    Status = "failed"
	StatusCancelled Status = "cancelled"
)

// Job represents an async solve job.
type Job struct {
	ID          string              `json:"id"`
	Status      Status              `json:"status"`
	CreatedAt   time.Time           `json:"created_at"`
	StartedAt   *time.Time          `json:"started_at,omitempty"`
	CompletedAt *time.Time          `json:"completed_at,omitempty"`
	Request     *model.SolveRequest `json:"request,omitempty"`
	Result      *model.SolveResult  `json:"result,omitempty"`
	Error       string              `json:"error,omitempty"`
	cancel      context.CancelFunc
}

// Store is a thread-safe in-memory job store.
type Store struct {
	mu   sync.RWMutex
	jobs map[string]*Job
}

// NewStore creates a new Store.
func NewStore() *Store {
	return &Store{jobs: make(map[string]*Job)}
}

// Create adds a new job in pending state and returns it.
func (s *Store) Create(id string, req *model.SolveRequest) *Job {
	j := &Job{
		ID:        id,
		Status:    StatusPending,
		CreatedAt: time.Now(),
		Request:   req,
	}
	s.mu.Lock()
	s.jobs[id] = j
	s.mu.Unlock()
	return j
}

// Get retrieves a job by ID. Returns nil if not found.
func (s *Store) Get(id string) *Job {
	s.mu.RLock()
	j := s.jobs[id]
	s.mu.RUnlock()
	return j
}

// SetRunning transitions a job from pending to running.
func (s *Store) SetRunning(id string, cancel context.CancelFunc) {
	now := time.Now()
	s.mu.Lock()
	if j, ok := s.jobs[id]; ok && j.Status == StatusPending {
		j.Status = StatusRunning
		j.StartedAt = &now
		j.cancel = cancel
	}
	s.mu.Unlock()
}

// SetDone transitions a job from running to done with a result.
func (s *Store) SetDone(id string, result *model.SolveResult) {
	now := time.Now()
	s.mu.Lock()
	if j, ok := s.jobs[id]; ok {
		j.Status = StatusDone
		j.CompletedAt = &now
		j.Result = result
	}
	s.mu.Unlock()
}

// SetFailed transitions a job to failed with an error message.
func (s *Store) SetFailed(id string, errMsg string) {
	now := time.Now()
	s.mu.Lock()
	if j, ok := s.jobs[id]; ok {
		j.Status = StatusFailed
		j.CompletedAt = &now
		j.Error = errMsg
	}
	s.mu.Unlock()
}

// Cancel transitions a job to cancelled and calls its cancel function.
func (s *Store) Cancel(id string) bool {
	s.mu.Lock()
	j, ok := s.jobs[id]
	if ok {
		if j.Status == StatusPending || j.Status == StatusRunning {
			j.Status = StatusCancelled
			if j.cancel != nil {
				j.cancel()
			}
		} else {
			ok = false
		}
	}
	s.mu.Unlock()
	return ok
}

// List returns all jobs.
func (s *Store) List() []*Job {
	s.mu.RLock()
	out := make([]*Job, 0, len(s.jobs))
	for _, j := range s.jobs {
		out = append(out, j)
	}
	s.mu.RUnlock()
	return out
}
