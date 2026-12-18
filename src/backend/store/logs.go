package store

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

type LogEntry struct {
	Seq       uint64         `json:"seq"`
	Timestamp string         `json:"timestamp"`
	Level     string         `json:"level"`
	Event     string         `json:"event"`
	Scenario  string         `json:"scenario,omitempty"`
	RecordID  string         `json:"record_id,omitempty"`
	Message   string         `json:"message"`
	Details   map[string]any `json:"details,omitempty"`
}

type LogFilter struct {
	Level    string
	Scenario string
	RecordID string
	SinceSeq uint64
	Limit    int
}

type LogStore struct {
	mu       sync.Mutex
	capacity int
	seq      uint64
	items    []LogEntry
	waiters  map[chan struct{}]struct{}
}

func NewLogStore(capacity int) *LogStore {
	if capacity <= 0 {
		capacity = 2000
	}
	return &LogStore{
		capacity: capacity,
		items:    make([]LogEntry, 0, capacity),
		waiters:  make(map[chan struct{}]struct{}),
	}
}

func (s *LogStore) Add(level, event, scenario, recordID, message string, details map[string]any) LogEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	entry := LogEntry{
		Seq:       s.seq,
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Level:     level,
		Event:     event,
		Scenario:  scenario,
		RecordID:  recordID,
		Message:   message,
		Details:   details,
	}
	if len(s.items) >= s.capacity {
		copy(s.items, s.items[1:])
		s.items[len(s.items)-1] = entry
	} else {
		s.items = append(s.items, entry)
	}
	for ch := range s.waiters {
		select {
		case ch <- struct{}{}:
		default:
		}
		delete(s.waiters, ch)
	}
	return entry
}

func (s *LogStore) CurrentSeq() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.seq
}

func (s *LogStore) Query(f LogFilter) ([]LogEntry, uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}
	var sinceSeq uint64 = f.SinceSeq
	out := make([]LogEntry, 0, limit)
	for i := len(s.items) - 1; i >= 0 && len(out) < limit; i-- {
		e := s.items[i]
		if e.Seq <= sinceSeq {
			continue
		}
		if f.Level != "" && e.Level != f.Level {
			continue
		}
		if f.Scenario != "" && e.Scenario != f.Scenario {
			continue
		}
		if f.RecordID != "" && e.RecordID != f.RecordID {
			continue
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out, s.seq
}

func (s *LogStore) Wait(sinceSeq uint64, waitMs int) bool {
	if waitMs <= 0 {
		return false
	}
	if waitMs > 30000 {
		waitMs = 30000
	}
	s.mu.Lock()
	for _, e := range s.items {
		if e.Seq > sinceSeq {
			s.mu.Unlock()
			return true
		}
	}
	ch := make(chan struct{}, 1)
	s.waiters[ch] = struct{}{}
	s.mu.Unlock()

	timer := time.NewTimer(time.Duration(waitMs) * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ch:
		return true
	case <-timer.C:
		s.mu.Lock()
		delete(s.waiters, ch)
		s.mu.Unlock()
		return false
	}
}

func formatID(seq uint64) string {
	return fmt.Sprintf("rec-%06d", seq)
}

func hexPreview(data []byte, limit int) string {
	if len(data) > limit {
		data = data[:limit]
	}
	const digits = "0123456789abcdef"
	out := make([]byte, len(data)*2)
	for i, b := range data {
		out[i*2] = digits[b>>4]
		out[i*2+1] = digits[b&15]
	}
	return string(out)
}

func PreviewHex(data []byte, limit int) string {
	return hexPreview(data, limit)
}
