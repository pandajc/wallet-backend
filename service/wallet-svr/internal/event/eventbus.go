package event

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type DashboardEvent struct {
	Timestamp time.Time `json:"timestamp"`
	TxType    string    `json:"tx_type"`
	Action    string    `json:"action"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	Amount    string    `json:"amount"`
	Token     string    `json:"token"`
	Status    string    `json:"status"`
	TxHash    string    `json:"tx_hash"`
}

type EventAction string

const (
	ActionCreated    EventAction = "created"
	ActionBroadcast  EventAction = "broadcast"
	ActionDetected   EventAction = "detected"
	ActionConfirmed  EventAction = "confirmed"
)

const maxHistory = 100

type SseHandler struct {
	clients map[chan *DashboardEvent]struct{}
	mu      sync.RWMutex
	history []*DashboardEvent
	histMu  sync.RWMutex
	stopCh  chan struct{}
}

func NewSseHandler() *SseHandler {
	return &SseHandler{
		clients: make(map[chan *DashboardEvent]struct{}),
		history: make([]*DashboardEvent, 0, maxHistory),
		stopCh:  make(chan struct{}),
	}
}

func (h *SseHandler) Serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/event-stream")
	w.Header().Add("Cache-Control", "no-cache")
	w.Header().Add("Connection", "keep-alive")

	clientChan := make(chan *DashboardEvent, 50)
	h.mu.Lock()
	h.clients[clientChan] = struct{}{}
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		delete(h.clients, clientChan)
		h.mu.Unlock()
		close(clientChan)
	}()

	for _, evt := range h.GetHistory() {
		data, _ := json.Marshal(evt)
		fmt.Fprintf(w, "data: %s\n\n", data)
	}
	w.(http.Flusher).Flush()

	for {
		select {
		case evt := <-clientChan:
			data, _ := json.Marshal(evt)
			fmt.Fprintf(w, "data: %s\n\n", data)
			w.(http.Flusher).Flush()
		case <-r.Context().Done():
			return
		}
	}
}

func (h *SseHandler) Publish(evt *DashboardEvent) {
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

func (h *SseHandler) appendHistory(evt *DashboardEvent) {
	h.histMu.Lock()
	defer h.histMu.Unlock()
	if len(h.history) >= maxHistory {
		h.history = h.history[1:]
	}
	h.history = append(h.history, evt)
}

func (h *SseHandler) GetHistory() []*DashboardEvent {
	h.histMu.RLock()
	defer h.histMu.RUnlock()
	result := make([]*DashboardEvent, len(h.history))
	copy(result, h.history)
	return result
}

func (h *SseHandler) Stop() {
	close(h.stopCh)
}

// EventBus 内部事件发布订阅，logic 通过 svcCtx.EventBus.Publish 发事件，
// SSE bridge 订阅后推送给网页。没有订阅者时静默丢弃。
type EventBus struct {
	subscribers []chan *DashboardEvent
	mu          sync.RWMutex
}

func NewEventBus() *EventBus {
	return &EventBus{}
}

func (bus *EventBus) Publish(evt *DashboardEvent) {
	bus.mu.RLock()
	defer bus.mu.RUnlock()
	for _, ch := range bus.subscribers {
		select {
		case ch <- evt:
		default:
		}
	}
}

func (bus *EventBus) Subscribe() chan *DashboardEvent {
	ch := make(chan *DashboardEvent, 100)
	bus.mu.Lock()
	bus.subscribers = append(bus.subscribers, ch)
	bus.mu.Unlock()
	return ch
}

func (bus *EventBus) Unsubscribe(ch chan *DashboardEvent) {
	bus.mu.Lock()
	defer bus.mu.Unlock()
	for i, sub := range bus.subscribers {
		if sub == ch {
			bus.subscribers = append(bus.subscribers[:i], bus.subscribers[i+1:]...)
			return
		}
	}
}
