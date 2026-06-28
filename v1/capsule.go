package main

// capsule.go — THE ATOMS.
// A Capsule is just "some state + operations on it". Each kind below is one atom.
// The L1 config (sim.yaml) calls these operations by name, e.g. users.Get("alice").

// Clock owns time. The whole point: you can Advance() it instead of waiting.
type Clock struct{ now int64 }

func NewClock() *Clock              { return &Clock{} }
func (c *Clock) Now() int64        { return c.now }
func (c *Clock) Advance(s int64) int64 { c.now += s; return c.now }

// Store owns a key/value map.
type Store struct{ data map[string]any }

func NewStore() *Store           { return &Store{data: map[string]any{}} }
func (s *Store) Get(k string) any      { return s.data[k] }
func (s *Store) Set(k string, v any) any { s.data[k] = v; return v }

// Counter owns named counters.
type Counter struct{ data map[string]int }

func NewCounter() *Counter        { return &Counter{data: map[string]int{}} }
func (c *Counter) Incr(k string) int  { c.data[k]++; return c.data[k] }
func (c *Counter) Get(k string) int   { return c.data[k] }
func (c *Counter) Reset(k string) int { c.data[k] = 0; return 0 }

// NewCapsule builds a capsule from its kind name (used by the engine).
func NewCapsule(kind string) any {
	switch kind {
	case "Clock":
		return NewClock()
	case "Store":
		return NewStore()
	case "Counter":
		return NewCounter()
	}
	panic("unknown capsule kind: " + kind)
}
