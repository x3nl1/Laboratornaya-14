package shard

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Coordinator управляет членством сборщика в кластере.
//
// При старте узел вызывает Join, который регистрирует его под уникальным
// именем (например, hostname) и возвращает текущее распределение шардов:
// общее количество узлов и индекс текущего узла.  Coordinator также
// уведомляет о ребалансировке через канал Updates().
//
// Реализация может опираться на etcd (см. EtcdCoordinator) или на
// in-memory mock для тестов (см. MemCoordinator).
type Coordinator interface {
	Join(ctx context.Context, owner string) (Assignment, error)
	Updates() <-chan Assignment
	Close() error
}

// MemCoordinator — in-memory реализация для тестов и локального запуска
// без etcd.  Все операции потокобезопасны.
type MemCoordinator struct {
	mu      sync.Mutex
	members []string
	updates chan Assignment
	closed  bool
}

// NewMemCoordinator создаёт новый координатор без внешних зависимостей.
func NewMemCoordinator() *MemCoordinator {
	return &MemCoordinator{
		updates: make(chan Assignment, 16),
	}
}

// Join регистрирует узел и возвращает текущее назначение.
func (m *MemCoordinator) Join(_ context.Context, owner string) (Assignment, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return Assignment{}, errClosed
	}
	if !contains(m.members, owner) {
		m.members = append(m.members, owner)
		sort.Strings(m.members)
	}
	a := m.assignmentLocked(owner)
	m.broadcastLocked()
	return a, nil
}

// Leave удаляет узел из членов кластера (для тестов graceful shutdown).
func (m *MemCoordinator) Leave(owner string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, n := range m.members {
		if n == owner {
			m.members = append(m.members[:i], m.members[i+1:]...)
			break
		}
	}
	m.broadcastLocked()
}

// Updates возвращает канал нотификаций об изменении состава кластера.
func (m *MemCoordinator) Updates() <-chan Assignment { return m.updates }

// Close закрывает координатор и канал нотификаций.
func (m *MemCoordinator) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil
	}
	m.closed = true
	close(m.updates)
	return nil
}

func (m *MemCoordinator) assignmentLocked(owner string) Assignment {
	for i, n := range m.members {
		if n == owner {
			return Assignment{ShardID: i, Total: len(m.members), Owner: owner}
		}
	}
	return Assignment{ShardID: 0, Total: len(m.members), Owner: owner}
}

func (m *MemCoordinator) broadcastLocked() {
	if m.closed {
		return
	}
	for _, n := range m.members {
		// неблокирующая отправка: если получатель не успевает, последняя
		// версия всё равно догонит при следующем апдейте
		select {
		case m.updates <- m.assignmentLocked(n):
		default:
		}
	}
}

// ParseShardEnv разбирает явное задание шардинга из переменных окружения
// (например, SHARD_ID=0 SHARD_TOTAL=3).  Возвращает (-1, -1, false) если
// конфиг не задан полностью.
func ParseShardEnv(get func(string) string) (id, total int, ok bool) {
	idStr := strings.TrimSpace(get("SHARD_ID"))
	totStr := strings.TrimSpace(get("SHARD_TOTAL"))
	if idStr == "" || totStr == "" {
		return -1, -1, false
	}
	idV, err := strconv.Atoi(idStr)
	if err != nil {
		return -1, -1, false
	}
	totV, err := strconv.Atoi(totStr)
	if err != nil || totV <= 0 || idV < 0 || idV >= totV {
		return -1, -1, false
	}
	return idV, totV, true
}

func contains(xs []string, x string) bool {
	for _, s := range xs {
		if s == x {
			return true
		}
	}
	return false
}

type closedError struct{}

func (closedError) Error() string { return "shard: coordinator closed" }

var errClosed = closedError{}
