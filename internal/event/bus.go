package event

import "sync"

type Handler func(topic string, payload any)

type Record struct {
	Seq     int64
	Topic   string
	Payload any
}

type Bus struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
	seq      int64
	log      []Record
}

func New() *Bus {
	return &Bus{handlers: map[string][]Handler{}}
}

func (b *Bus) Subscribe(topic string, handler Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[topic] = append(b.handlers[topic], handler)
}

func (b *Bus) Publish(topic string, payload any) error {
	b.mu.Lock()
	b.seq++
	rec := Record{Seq: b.seq, Topic: topic, Payload: payload}
	b.log = append(b.log, rec)
	handlers := make([]Handler, 0, 4)
	for key, list := range b.handlers {
		if key == "" || key == topic {
			handlers = append(handlers, list...)
		}
	}
	b.mu.Unlock()
	for _, handler := range handlers {
		handler(topic, payload)
	}
	return nil
}

func (b *Bus) Records() []Record {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]Record, len(b.log))
	copy(out, b.log)
	return out
}

func (b *Bus) Count(topic string) int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	count := 0
	for _, rec := range b.log {
		if rec.Topic == topic {
			count++
		}
	}
	return count
}

func (b *Bus) Seq() int64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.seq
}
