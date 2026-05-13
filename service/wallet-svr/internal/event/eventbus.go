package event

import (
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
	// scan progress fields, only for scan_progress events
	ScannedBlock int64   `json:"scanned_block,omitempty"`
	LatestBlock  int64   `json:"latest_block,omitempty"`
	Progress     float64 `json:"progress,omitempty"`
}

type EventAction string

const (
	ActionCreated   EventAction = "created"
	ActionBroadcast EventAction = "broadcast"
	ActionDetected  EventAction = "detected"
	ActionConfirmed EventAction = "confirmed"
)

// EventBus 内部事件发布订阅，logic 通过 svcCtx.EventBus.Publish 发事件，
// SSE bridge 订阅后推送给网页。没有订阅者时静默丢弃。
type EventBus struct {
	subscribers map[chan *DashboardEvent]bool
	mu          sync.RWMutex
}

func NewEventBus() *EventBus {
	return &EventBus{
		subscribers: make(map[chan *DashboardEvent]bool),
	}
}

func (bus *EventBus) Publish(evt *DashboardEvent) {
	bus.mu.RLock()
	defer bus.mu.RUnlock()
	for ch := range bus.subscribers {
		select {
		case ch <- evt:
		default:
		}
	}
}

func (bus *EventBus) Subscribe() chan *DashboardEvent {
	ch := make(chan *DashboardEvent, 100)
	bus.mu.Lock()
	bus.subscribers[ch] = true
	bus.mu.Unlock()
	return ch
}

func (bus *EventBus) Unsubscribe(ch chan *DashboardEvent) {
	bus.mu.Lock()
	delete(bus.subscribers, ch)
	bus.mu.Unlock()
	close(ch)
}
