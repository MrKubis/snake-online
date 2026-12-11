package api

import (
	"context"
	"strings"
	"sync"
)

type Hub struct {
	mu          sync.RWMutex
	connections map[string]chan string // playerId -> channel
}

func (h *Hub) Register(id string) (chan string, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, exists := h.connections[id]; exists {
		return nil, false
	}

	ch := make(chan string, 1)
	h.connections[id] = ch
	return ch, true
}

func (h *Hub) Unregister(id string, ch chan string) {
	h.mu.Lock()
	if h.connections[id] == ch {
		delete(h.connections, id)
	}
	h.mu.Unlock()
}

func (s *Server) RunHub(ctx context.Context) {
	sub := s.rdb.PSubscribe(ctx, "player:*")
	defer sub.Close()
	for m := range sub.Channel() {
		id := strings.TrimPrefix(m.Channel, "player:")
		s.hub.mu.RLock()
		ch, ok := s.hub.connections[id]
		s.hub.mu.RUnlock()
		if ok {
			select {
			case ch <- m.Payload:
			default:
			}
		}
	}
}

func NewHub() *Hub {
	return &Hub{
		connections: map[string]chan string{},
	}
}
