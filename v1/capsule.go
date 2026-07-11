package main

import (
	"math/rand"
	"sync"
	"time"
)

// capsule.go — THE ATOMS.
// A Capsule is just "some state + operations on it". Each kind below is one atom.
// The L1 config (sim.yaml) calls these operations by name, e.g. users.Get("alice").
//
// Every capsule guards its state with a mutex: Go's HTTP server runs each
// request in its own goroutine, so concurrent requests hit these methods at
// the same time. Without locking, concurrent map writes crash the process.

// Clock owns time. The whole point: you can Advance() it instead of waiting.
type Clock struct {
	mu  sync.Mutex
	now int64
}

func NewClock() *Clock { return &Clock{} }
func (c *Clock) Now() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}
func (c *Clock) Advance(s int64) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now += s
	return c.now
}

// Store owns a key/value map.
type Store struct {
	mu   sync.Mutex
	data map[string]any
}

func NewStore() *Store { return &Store{data: map[string]any{}} }
func (s *Store) Get(k string) any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data[k]
}
func (s *Store) Set(k string, v any) any {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[k] = v
	return v
}
func (s *Store) Delete(k string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.data[k]
	delete(s.data, k)
	return ok
}

// Counter owns named counters.
type Counter struct {
	mu   sync.Mutex
	data map[string]int
}

func NewCounter() *Counter { return &Counter{data: map[string]int{}} }
func (c *Counter) Incr(k string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[k]++
	return c.data[k]
}
func (c *Counter) Get(k string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.data[k]
}
func (c *Counter) Reset(k string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[k] = 0
	return 0
}

// Chaos owns a random source. Roll(p) is true with probability p.  (feature 5: failure injection)
// Seed() makes it deterministic — same seed => same sequence => reproducible agent tests.
// math/rand.Rand is NOT safe for concurrent use, so this needs a lock too.
type Chaos struct {
	mu sync.Mutex
	r  *rand.Rand
}

func NewChaos() *Chaos { return &Chaos{r: rand.New(rand.NewSource(time.Now().UnixNano()))} }
func (c *Chaos) Roll(p float64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.r.Float64() < p
}
func (c *Chaos) Seed(s int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.r = rand.New(rand.NewSource(int64(s)))
	return true
}

// Latency just sleeps. Delay(ms) blocks the response for ms milliseconds.  (feature 6)
// Stateless — no lock needed.
type Latency struct{}

func NewLatency() *Latency          { return &Latency{} }
func (l *Latency) Delay(ms int) int { time.Sleep(time.Duration(ms) * time.Millisecond); return ms }

// RateLimiter owns per-key hit timestamps and answers "is this request allowed?".  (feature 7)
// Allow(key, limit, window, now): true if fewer than `limit` hits happened in the last `window` seconds.
// It uses the simulated `now`, so you can time-travel to test window resets.
type RateLimiter struct {
	mu   sync.Mutex
	hits map[string][]int64
}

func NewRateLimiter() *RateLimiter { return &RateLimiter{hits: map[string][]int64{}} }
func (rl *RateLimiter) Allow(key string, limit, window int, now int64) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	cutoff := now - int64(window)
	kept := rl.hits[key][:0]
	for _, t := range rl.hits[key] {
		if t > cutoff {
			kept = append(kept, t)
		}
	}
	if len(kept) >= limit {
		rl.hits[key] = kept
		return false
	}
	rl.hits[key] = append(kept, now)
	return true
}

// Workflow owns each entity's current state and only allows valid transitions.  (feature 3)
// Start(id, initial) begins a workflow; Move(id, from, to) succeeds only if the entity
// is currently in `from` — enforcing order (can't ship before paying).
type Workflow struct {
	mu    sync.Mutex
	state map[string]string
}

func NewWorkflow() *Workflow                        { return &Workflow{state: map[string]string{}} }
func (w *Workflow) Start(id, initial string) string {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.state[id] = initial
	return initial
}
func (w *Workflow) State(id string) string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.state[id]
}
func (w *Workflow) Move(id, from, to string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.state[id] != from {
		return false
	}
	w.state[id] = to
	return true
}

// NewCapsule builds a capsule from its kind name (used by the engine).
func NewCapsule(kind string) any {
	switch kind {
	case "Clock":
		return NewClock()
	case "Store":
		return NewStore()
	case "Counter":
		return NewCounter()
	case "Chaos":
		return NewChaos()
	case "Latency":
		return NewLatency()
	case "RateLimiter":
		return NewRateLimiter()
	case "Workflow":
		return NewWorkflow()
	}
	panic("unknown capsule kind: " + kind)
}
