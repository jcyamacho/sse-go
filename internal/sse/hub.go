package sse

import "sync"

type Publisher interface {
	Publish(Event)
}

type Subscriber interface {
	Subscribe() chan Event
	Unsubscribe(chan Event)
}

type Hub struct {
	mx      sync.RWMutex
	clients map[chan Event]struct{}
	buffer  int
}

func NewHub(buffer int) *Hub {
	if buffer <= 0 {
		buffer = 10
	}

	return &Hub{
		clients: make(map[chan Event]struct{}),
		buffer:  buffer,
	}
}

func (h *Hub) Subscribe() chan Event {
	ch := make(chan Event, h.buffer)

	h.mx.Lock()
	h.clients[ch] = struct{}{}
	h.mx.Unlock()

	return ch
}

func (h *Hub) Unsubscribe(ch chan Event) {
	h.mx.Lock()
	defer h.mx.Unlock()

	if _, ok := h.clients[ch]; !ok {
		return
	}

	delete(h.clients, ch)
	close(ch)
}

func (h *Hub) Publish(event Event) {
	h.mx.RLock()
	defer h.mx.RUnlock()

	for ch := range h.clients {
		select {
		case ch <- event:
		default:
			// Skip slow subscribers to avoid blocking publishers.
		}
	}
}
