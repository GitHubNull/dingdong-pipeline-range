package store

import (
	"sort"
	"sync"
	"time"
)

const (
	ListPreviewLimit  = 1024
	DetailPreviewLimit = 64 * 1024
)

type Validation struct {
	OK            bool   `json:"ok"`
	Reason        string `json:"reason,omitempty"`
	Code          string `json:"code,omitempty"`
	Algorithm     string `json:"algorithm,omitempty"`
	DecryptedText string `json:"decrypted_text,omitempty"`
	BodySHA256    string `json:"body_sha256,omitempty"`
	Extra         map[string]any `json:"extra,omitempty"`
}

type Record struct {
	ID               string            `json:"id"`
	Seq              uint64            `json:"seq"`
	Timestamp        string            `json:"timestamp"`
	Scenario         string            `json:"scenario"`
	Method           string            `json:"method"`
	Path             string            `json:"path"`
	Query            string            `json:"query"`
	Host             string            `json:"host"`
	RequestHeaders   map[string]string `json:"request_headers"`
	BodyBytes        int               `json:"body_bytes"`
	BodySHA256       string            `json:"body_sha256"`
	BodyPreviewHex   string            `json:"body_preview_hex"`
	RequestBodyB64   string            `json:"request_body_base64,omitempty"`
	Validation       Validation        `json:"validation"`
	Status           int               `json:"status"`
	ResponseHeaders  map[string]string `json:"response_headers,omitempty"`
	ResponseBytes    int               `json:"response_bytes"`
	ResponseBodySHA256 string          `json:"response_body_sha256"`
	ResponsePreviewHex string          `json:"response_preview_hex,omitempty"`
	ResponseBodyB64  string            `json:"response_body_base64,omitempty"`
}

type RecordFilter struct {
	Scenario     string
	Limit        int
	SinceID      string
	SinceSeq     uint64
	ValidationOK *bool
}

type RecordStore struct {
	mu       sync.Mutex
	capacity int
	seq      uint64
	items    []Record
	waiters  map[chan struct{}]struct{}
}

func NewRecordStore(capacity int) *RecordStore {
	if capacity <= 0 {
		capacity = 200
	}
	return &RecordStore{
		capacity: capacity,
		items:    make([]Record, 0, capacity),
		waiters:  make(map[chan struct{}]struct{}),
	}
}

func (s *RecordStore) Capacity() int {
	return s.capacity
}

func (s *RecordStore) Add(rec Record) Record {
	s.mu.Lock()
	s.seq++
	rec.Seq = s.seq
	rec.ID = formatID(s.seq)
	rec.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
	if len(s.items) >= s.capacity {
		copy(s.items, s.items[1:])
		s.items[len(s.items)-1] = rec
	} else {
		s.items = append(s.items, rec)
	}
	s.notifyLocked()
	s.mu.Unlock()
	return rec
}

func (s *RecordStore) CurrentSeq() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.seq
}

func (s *RecordStore) Get(id string) (Record, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := len(s.items) - 1; i >= 0; i-- {
		if s.items[i].ID == id {
			return cloneRecord(s.items[i]), true
		}
	}
	return Record{}, false
}

// List returns matching records ordered newest first.
func (s *RecordStore) List(f RecordFilter) []Record {
	s.mu.Lock()
	defer s.mu.Unlock()
	limit := f.Limit
	if limit <= 0 {
		limit = 20
	}
	var sinceSeq uint64 = f.SinceSeq
	if f.SinceID != "" {
		for _, r := range s.items {
			if r.ID == f.SinceID {
				sinceSeq = r.Seq
				break
			}
		}
	}
	out := make([]Record, 0, limit)
	for i := len(s.items) - 1; i >= 0 && len(out) < limit; i-- {
		r := s.items[i]
		if r.Seq <= sinceSeq {
			continue
		}
		if f.Scenario != "" && r.Scenario != f.Scenario {
			continue
		}
		if f.ValidationOK != nil && r.Validation.OK != *f.ValidationOK {
			continue
		}
		out = append(out, cloneRecord(r))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq > out[j].Seq })
	return out
}

func (s *RecordStore) Reset() int {
	s.mu.Lock()
	cleared := len(s.items)
	s.items = s.items[:0]
	s.notifyLocked()
	s.mu.Unlock()
	return cleared
}

// Wait blocks until a record newer than sinceSeq arrives or waitMs elapses.
func (s *RecordStore) Wait(sinceSeq uint64, waitMs int) bool {
	if waitMs <= 0 {
		return false
	}
	if waitMs > 30000 {
		waitMs = 30000
	}
	s.mu.Lock()
	for _, r := range s.items {
		if r.Seq > sinceSeq {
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

func (s *RecordStore) notifyLocked() {
	for ch := range s.waiters {
		select {
		case ch <- struct{}{}:
		default:
		}
		delete(s.waiters, ch)
	}
}

func cloneRecord(r Record) Record {
	cp := r
	cp.RequestHeaders = cloneMap(r.RequestHeaders)
	cp.ResponseHeaders = cloneMap(r.ResponseHeaders)
	if r.Validation.Extra != nil {
		cp.Validation.Extra = make(map[string]any, len(r.Validation.Extra))
		for k, v := range r.Validation.Extra {
			cp.Validation.Extra[k] = v
		}
	}
	return cp
}

func cloneMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	cp := make(map[string]string, len(m))
	for k, v := range m {
		cp[k] = v
	}
	return cp
}
