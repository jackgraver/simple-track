package events

import (
	"errors"
	"sync"
)

// maxStreams caps one user's open streams (a stream is a visible tab).
const maxStreams = 20

var (
	errClosed  = errors.New("events: hub closed")
	errTooMany = errors.New("events: too many open streams")
)

// EventHub passes change signals to the open streams of the users they concern. It is in memory, so it
// only reaches clients of this process: a second backend would need something like Postgres
// LISTEN/NOTIFY between them.
type EventHub struct {
	mu      sync.Mutex
	streams map[uint]map[*stream]struct{}
	done    chan struct{}
	closed  bool
}

func NewEventHub() *EventHub {
	return &EventHub{streams: map[uint]map[*stream]struct{}{}, done: make(chan struct{})}
}

// stream is one client's undelivered signals. They only say what changed, so repeats collapse and a
// slow client never holds more than one per topic.
type stream struct {
	mu      sync.Mutex
	pending []string
	wake    chan struct{}
}

func (s *stream) add(topic string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.pending {
		if t == topic {
			return
		}
	}
	s.pending = append(s.pending, topic)
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *stream) take() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.pending
	s.pending = nil
	return out
}

func (h *EventHub) subscribe(userID uint) (*stream, func(), error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil, nil, errClosed
	}
	if len(h.streams[userID]) >= maxStreams {
		return nil, nil, errTooMany
	}
	s := &stream{wake: make(chan struct{}, 1)}
	if h.streams[userID] == nil {
		h.streams[userID] = map[*stream]struct{}{}
	}
	h.streams[userID][s] = struct{}{}
	return s, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.streams[userID], s)
		if len(h.streams[userID]) == 0 {
			delete(h.streams, userID)
		}
	}, nil
}

// publish never waits on a client.
func (h *EventHub) publish(userIDs []uint, topic string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, id := range userIDs {
		for s := range h.streams[id] {
			s.add(topic)
		}
	}
}

// Close ends every stream and refuses new ones.
func (h *EventHub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.closed {
		h.closed = true
		close(h.done)
	}
}
