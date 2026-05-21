package sink

import "github.com/x3nl1/laboratornaya-14/go-collector/internal/window"

// Sink — общий интерфейс приёмника агрегатов.  Реализации:
// JSONLSink (файл), NATSSink (поток), MultiSink (вещание в несколько
// мест одновременно).
type Sink interface {
	Write(batch []window.Aggregate) error
	Close() error
}

// MultiSink дублирует записи во все вложенные стоки.  Ошибка одного
// стока не прерывает запись в остальные; возвращается первая ошибка.
type MultiSink struct {
	sinks []Sink
}

// NewMultiSink создаёт MultiSink из произвольного числа стоков.
func NewMultiSink(sinks ...Sink) *MultiSink {
	return &MultiSink{sinks: sinks}
}

// Write вещает batch во все стоки.
func (m *MultiSink) Write(batch []window.Aggregate) error {
	var firstErr error
	for _, s := range m.sinks {
		if err := s.Write(batch); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// Close закрывает все вложенные стоки.
func (m *MultiSink) Close() error {
	var firstErr error
	for _, s := range m.sinks {
		if err := s.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
