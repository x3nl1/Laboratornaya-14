package sink

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/nats-io/nats.go"

	"github.com/x3nl1/laboratornaya-14/go-collector/internal/window"
)

// NATSSink публикует агрегаты в указанную NATS-тему.
//
// Каждый агрегат сериализуется в JSON и отправляется отдельным сообщением,
// что позволяет Python-подписчику обрабатывать поток в реальном времени.
type NATSSink struct {
	mu     sync.Mutex
	conn   *nats.Conn
	topic  string
	closed bool
}

// NewNATSSink подключается к NATS и возвращает sink, готовый к Write.
func NewNATSSink(url, topic string) (*NATSSink, error) {
	if url == "" {
		url = nats.DefaultURL
	}
	if topic == "" {
		return nil, fmt.Errorf("nats: empty topic")
	}
	c, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}
	return &NATSSink{conn: c, topic: topic}, nil
}

// Write публикует batch агрегатов.
func (s *NATSSink) Write(batch []window.Aggregate) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return fmt.Errorf("nats sink: closed")
	}
	for _, a := range batch {
		b, err := json.Marshal(a)
		if err != nil {
			return fmt.Errorf("marshal: %w", err)
		}
		if err := s.conn.Publish(s.topic, b); err != nil {
			return fmt.Errorf("publish: %w", err)
		}
	}
	return s.conn.Flush()
}

// Close мягко закрывает соединение.
func (s *NATSSink) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	s.conn.Close()
	return nil
}
