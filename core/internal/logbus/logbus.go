// Package logbus keeps a bounded, concurrency-safe log of what the host is
// doing and mirrors every entry to the console so the installer can show it
// live on whichever platform it is running on.
package logbus

import (
	"fmt"
	"io"
	"sync"
	"time"
)

// Entry is one log line. The JSON tags are what the admin panel consumes.
type Entry struct {
	Time    string `json:"time"`
	Source  string `json:"source"`
	Level   string `json:"level"`
	Message string `json:"message"`
}

// Bus is a ring buffer of the last Max entries plus an optional writer
// (normally stdout).
type Bus struct {
	mu      sync.Mutex
	entries []Entry
	max     int
	out     io.Writer
}

// New creates a Bus that keeps at most max entries. out may be nil.
func New(max int, out io.Writer) *Bus {
	if max <= 0 {
		max = 500
	}
	return &Bus{max: max, out: out}
}

// Add appends one formatted entry. It is safe to call from many goroutines.
func (b *Bus) Add(source, level, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	e := Entry{
		Time:    time.Now().Format("15:04:05"),
		Source:  source,
		Level:   level,
		Message: msg,
	}
	b.mu.Lock()
	b.entries = append(b.entries, e)
	if len(b.entries) > b.max {
		b.entries = b.entries[len(b.entries)-b.max:]
	}
	out := b.out
	b.mu.Unlock()

	if out != nil {
		fmt.Fprintf(out, "%s [%s] %s\n", e.Time, source, msg)
	}
}

// Tail returns at most n of the most recent entries (oldest first).
func (b *Bus) Tail(n int) []Entry {
	b.mu.Lock()
	defer b.mu.Unlock()
	if n <= 0 || n > len(b.entries) {
		n = len(b.entries)
	}
	out := make([]Entry, n)
	copy(out, b.entries[len(b.entries)-n:])
	return out
}

// Len returns how many entries are currently buffered.
func (b *Bus) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.entries)
}
