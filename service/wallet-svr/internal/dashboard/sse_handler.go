package dashboard

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"wallet-backend/service/wallet-svr/internal/event"
)

const maxHistory = 100

type SseHandler struct {
	clients map[chan *event.DashboardEvent]bool
	mu      sync.RWMutex
	ring    [maxHistory]*event.DashboardEvent
	head    int
	count   int
	histMu  sync.RWMutex
}

func NewSseHandler() *SseHandler {
	return &SseHandler{
		clients: make(map[chan *event.DashboardEvent]bool),
	}
}

func (h *SseHandler) Serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/event-stream")
	w.Header().Add("Cache-Control", "no-cache")
	w.Header().Add("Connection", "keep-alive")

	clientChan := make(chan *event.DashboardEvent, 50)
	h.mu.Lock()
	h.clients[clientChan] = true
	h.mu.Unlock()

	defer h.removeClient(clientChan)

	for _, evt := range h.getHistory() {
		writeSseEvent(w, evt)
	}
	w.(http.Flusher).Flush()

	for {
		select {
		case evt := <-clientChan:
			writeSseEvent(w, evt)
			w.(http.Flusher).Flush()
		case <-r.Context().Done():
			return
		}
	}
}

func writeSseEvent(w http.ResponseWriter, evt *event.DashboardEvent) {
	data, _ := json.Marshal(evt)
	fmt.Fprintf(w, "data: %s\n\n", data)
}

func (h *SseHandler) Publish(evt *event.DashboardEvent) {
	h.appendHistory(evt)
	h.mu.RLock()
	defer h.mu.RUnlock()
	for ch := range h.clients {
		select {
		case ch <- evt:
		default:
		}
	}
}

func (h *SseHandler) appendHistory(evt *event.DashboardEvent) {
	h.histMu.Lock()
	defer h.histMu.Unlock()
	idx := (h.head + h.count) % maxHistory
	h.ring[idx] = evt
	if h.count < maxHistory {
		h.count++
	} else {
		h.head = (h.head + 1) % maxHistory
	}
}

func (h *SseHandler) getHistory() []*event.DashboardEvent {
	h.histMu.RLock()
	defer h.histMu.RUnlock()
	result := make([]*event.DashboardEvent, h.count)
	for i := 0; i < h.count; i++ {
		result[i] = h.ring[(h.head+i)%maxHistory]
	}
	return result
}

func (h *SseHandler) removeClient(ch chan *event.DashboardEvent) {
	h.mu.Lock()
	delete(h.clients, ch)
	h.mu.Unlock()
	close(ch)
}

func (h *SseHandler) Stop() {
	h.mu.Lock()
	for ch := range h.clients {
		delete(h.clients, ch)
		close(ch)
	}
	h.mu.Unlock()
}
