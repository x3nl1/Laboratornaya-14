// Package sink собирает агрегаты с tumbling-window и пишет их в один из
// "стоков": JSONL-файл, NATS-тему или Arrow IPC-поток.
package sink

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/x3nl1/laboratornaya-14/go-collector/internal/window"
)

// JSONLSink — асинхронная пакетная запись агрегатов в JSONL-файл
// (один JSON-объект на строку).
//
// Сборщик отдаёт батчи через Write; фоновый воркер сбрасывает буфер
// в файл либо когда накопилось batchSize записей, либо когда прошло
// flushEvery времени.  Это снижает количество операций ввода-вывода
// (см. задание 2 средней сложности из методички).
type JSONLSink struct {
	path       string
	batchSize  int
	flushEvery time.Duration

	mu     sync.Mutex
	buf    []window.Aggregate
	closed bool

	in   chan []window.Aggregate
	done chan struct{}
}

// NewJSONLSink создаёт sink, пишущий в указанный файл.  Каталог создаётся
// автоматически.  Если batchSize<=0, используется 100; flushEvery<=0 — 5с.
func NewJSONLSink(path string, batchSize int, flushEvery time.Duration) (*JSONLSink, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("mkdir: %w", err)
	}
	if batchSize <= 0 {
		batchSize = 100
	}
	if flushEvery <= 0 {
		flushEvery = 5 * time.Second
	}
	s := &JSONLSink{
		path:       path,
		batchSize:  batchSize,
		flushEvery: flushEvery,
		in:         make(chan []window.Aggregate, 16),
		done:       make(chan struct{}),
	}
	go s.run()
	return s, nil
}

// Write асинхронно отправляет агрегаты в sink.  Возвращает ошибку, только
// если sink уже закрыт.
func (s *JSONLSink) Write(batch []window.Aggregate) error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return fmt.Errorf("sink: closed")
	}
	s.mu.Unlock()
	s.in <- batch
	return nil
}

// Close дожидается записи всего буфера и закрывает sink.
func (s *JSONLSink) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	close(s.in)
	s.mu.Unlock()
	<-s.done
	return nil
}

func (s *JSONLSink) run() {
	defer close(s.done)
	ticker := time.NewTicker(s.flushEvery)
	defer ticker.Stop()

	for {
		select {
		case batch, ok := <-s.in:
			if !ok {
				_ = s.flush()
				return
			}
			s.buf = append(s.buf, batch...)
			if len(s.buf) >= s.batchSize {
				_ = s.flush()
			}
		case <-ticker.C:
			if len(s.buf) > 0 {
				_ = s.flush()
			}
		}
	}
}

func (s *JSONLSink) flush() error {
	if len(s.buf) == 0 {
		return nil
	}
	f, err := os.OpenFile(s.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	w := bufio.NewWriter(f)
	for _, a := range s.buf {
		b, err := json.Marshal(a)
		if err != nil {
			_ = f.Close()
			return fmt.Errorf("marshal: %w", err)
		}
		if _, err := w.Write(b); err != nil {
			_ = f.Close()
			return err
		}
		if err := w.WriteByte('\n'); err != nil {
			_ = f.Close()
			return err
		}
	}
	if err := w.Flush(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	s.buf = s.buf[:0]
	return nil
}
